package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func (s server) Staff(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	if !can(actor, "employees") && !can(actor, "company") && !can(actor, "hr") {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	ctx := r.Context()
	staff, err := s.queries.Staff(ctx)
	if err != nil {
		http.Error(w, "Cannot load staff", http.StatusInternalServerError)
		return
	}
	roles, err := s.queries.ListRoles(ctx)
	if err != nil {
		http.Error(w, "Cannot load roles", http.StatusInternalServerError)
		return
	}
	offices, err := s.queries.Offices(ctx)
	if err != nil {
		http.Error(w, "Cannot load offices", http.StatusInternalServerError)
		return
	}
	d := Directory{Employees: []Employee{}, Roles: []CompanyRole{}, Offices: []Office{}}
	for _, o := range offices {
		if actor.Privileged || slices.Contains(actor.Offices, o.ID) {
			d.Offices = append(d.Offices, Office{
				Id:      int(o.ID),
				Version: int(o.Version),
				Name:    o.Name,
				Address: o.Address,
				Zone:    o.Zone,
			})
		}
	}
	if !can(actor, "employees") {
		if can(actor, "hr") {
			for _, e := range staff {
				if !e.Privileged && covers(actor.Offices, e.Offices) {
					d.Employees = append(d.Employees, Employee{Id: int(e.ID), Name: e.Name, Active: e.Active, Offices: []int{}})
				}
			}
		}
		respond(w, d)
		return
	}
	for _, role := range roles {
		if role.Active && (actor.Privileged || !role.Privileged && permitted(actor, role.Permissions)) {
			d.Roles = append(d.Roles, CompanyRole{Id: int(role.ID), Name: role.Name})
		}
	}
	for _, e := range staff {
		if !actor.Privileged && (e.Privileged || !covers(actor.Offices, e.Offices)) {
			continue
		}
		ids := []int{}
		for _, id := range e.Offices {
			ids = append(ids, int(id))
		}
		d.Employees = append(d.Employees, Employee{
			Id:       int(e.ID),
			Version:  int(e.Version),
			Name:     e.Name,
			Subject:  e.Subject,
			Initials: e.Initials,
			Email:    e.Email,
			Phone:    e.Phone,
			Title:    e.Title,
			Role:     int(e.RoleID),
			Active:   e.Active,
			Offices:  ids,
		})
	}
	respond(w, d)
}

func covers(offices, assigned []int32) bool {
	for _, id := range assigned {
		if !slices.Contains(offices, id) {
			return false
		}
	}
	return true
}

func permitted(actor database.CurrentEmployeeRow, permissions []string) bool {
	for _, p := range permissions {
		if !slices.Contains(actor.Permissions, p) {
			return false
		}
	}
	return true
}

func (s server) AddOffice(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.employee(w, r, "company")
	if !ok {
		return
	}
	var office Office
	if !read(w, r, &office) {
		return
	}
	if _, err := time.LoadLocation(office.Zone); err != nil || office.Zone == "" || office.Zone == "Local" {
		http.Error(w, "Use an IANA time zone", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	if office.Id != 0 {
		if !officeAccess(actor, office.Id) || office.Version < 1 || office.Version > 2147483647 {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		n, err := q.EditOffice(ctx, database.EditOfficeParams{
			ID:      int32(office.Id),
			Version: int32(office.Version),
			Name:    office.Name,
			Address: office.Address,
			Zone:    office.Zone,
		})
		if err != nil || n != 1 || tx.Commit(ctx) != nil {
			http.Error(w, "Office not updated", http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	id, err := q.AddOffice(ctx, database.AddOfficeParams{Name: office.Name, Zone: office.Zone, Address: office.Address})
	if err != nil {
		http.Error(w, "Check office name", http.StatusConflict)
		return
	}
	if q.AssignOffice(ctx, database.AssignOfficeParams{
		EmployeeID: actor.ID,
		OfficeID:   id,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Office not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) SaveEmployee(w http.ResponseWriter, r *http.Request) {
	var e Employee
	if !read(w, r, &e) {
		return
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	if q.LockAccess(ctx) != nil {
		http.Error(w, "Access unavailable", http.StatusServiceUnavailable)
		return
	}
	actor, err := q.CurrentEmployee(ctx, sessionDigest(r))
	if err != nil || !actor.Privileged && !slices.Contains(actor.Permissions, "employees") {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	staff, err := q.Staff(ctx)
	if err != nil {
		http.Error(w, "Cannot load staff", http.StatusInternalServerError)
		return
	}
	roles, err := q.ListRoles(ctx)
	if err != nil {
		http.Error(w, "Cannot load roles", http.StatusInternalServerError)
		return
	}
	var previous database.StaffRow
	for _, person := range staff {
		if int(person.ID) == e.Id {
			previous = person
		}
	}
	if int(previous.ID) != e.Id || int(previous.Version) != e.Version {
		http.Error(w, "Reload employee", http.StatusConflict)
		return
	}
	// A delegated administrator cannot take over a more privileged identity.
	allowed := false
	for _, role := range roles {
		manageable := actor.Privileged || !role.Privileged && permitted(actor, role.Permissions)
		if previous.RoleID == role.ID && !manageable {
			http.Error(w, "Protected employee", http.StatusForbidden)
			return
		}
		if int(role.ID) == e.Role && role.Active && manageable {
			allowed = true
		}
	}
	if !allowed || !actor.Privileged && (!covers(actor.Offices, previous.Offices) || e.Id != 0 && previous.Subject != e.Subject) {
		http.Error(w, "Protected access", http.StatusForbidden)
		return
	}
	var id int32
	if e.Id == 0 {
		id, err = q.AddEmployee(ctx, database.AddEmployeeParams{
			Subject:  e.Subject,
			Name:     e.Name,
			Email:    e.Email,
			Phone:    e.Phone,
			Title:    e.Title,
			Initials: e.Initials,
			RoleID:   int32(e.Role),
			Active:   e.Active,
		})
	} else {
		id, err = q.EditEmployee(ctx, database.EditEmployeeParams{
			ID:       previous.ID,
			Version:  previous.Version,
			Subject:  e.Subject,
			Name:     e.Name,
			Email:    e.Email,
			Phone:    e.Phone,
			Title:    e.Title,
			Initials: e.Initials,
			RoleID:   int32(e.Role),
			Active:   e.Active,
		})
	}
	if err != nil {
		http.Error(w, "Invalid or duplicate employee", http.StatusConflict)
		return
	}
	if exists, err := q.HasAdmin(ctx); err != nil || !exists {
		http.Error(w, "Keep an active SuperUser", http.StatusConflict)
		return
	}
	if !e.Active || previous.Subject != e.Subject {
		if q.RevokeSessions(ctx, id) != nil {
			http.Error(w, "Cannot revoke sessions", http.StatusInternalServerError)
			return
		}
	}
	if q.RemoveMemberships(ctx, id) != nil {
		http.Error(w, "Cannot update memberships", http.StatusInternalServerError)
		return
	}
	for _, office := range e.Offices {
		if office <= 0 || office > 2147483647 || !actor.Privileged && !slices.Contains(actor.Offices, int32(office)) {
			http.Error(w, "Office access denied", http.StatusForbidden)
			return
		}
		if q.AssignOffice(ctx, database.AssignOfficeParams{EmployeeID: id, OfficeID: int32(office)}) != nil {
			http.Error(w, "Invalid office", http.StatusBadRequest)
			return
		}
	}
	details, err := json.Marshal(map[string]any{"role": e.Role, "active": e.Active, "offices": e.Offices, "identityChanged": previous.Subject != e.Subject})
	if err != nil || q.Audit(ctx, database.AuditParams{
		Actor:    actor.ID,
		Action:   "save employee",
		RecordID: id,
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Employee not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Company(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.employee(w, r, "company"); !ok {
		return
	}
	c, err := s.queries.CompanyInfo(r.Context())
	if err != nil {
		http.Error(w, "Company unavailable", http.StatusInternalServerError)
		return
	}
	respond(w, CompanyInfo{
		Name:     c.Name,
		Business: c.Business,
		Email:    c.Email,
		Phone:    c.Phone,
		Address:  c.Address,
		Version:  int(c.Version),
	})
}

func (s server) SaveCompany(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.employee(w, r, "company"); !ok {
		return
	}
	var c CompanyInfo
	if !read(w, r, &c) {
		return
	}
	if c.Version < 1 || c.Version > 2147483647 {
		http.Error(w, "Invalid version", http.StatusBadRequest)
		return
	}
	n, err := s.queries.UpdateCompany(r.Context(), database.UpdateCompanyParams{
		Name:     c.Name,
		Business: c.Business,
		Email:    c.Email,
		Phone:    c.Phone,
		Address:  c.Address,
		Version:  int32(c.Version),
	})
	if err != nil || n != 1 {
		http.Error(w, "Reload company settings", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) personnelAccess(r *http.Request, e database.CurrentEmployeeRow, id int) bool {
	people, err := s.queries.Staff(r.Context())
	if err != nil {
		return false
	}
	for _, p := range people {
		if int(p.ID) == id {
			return e.Privileged || !p.Privileged && covers(e.Offices, p.Offices)
		}
	}
	return false
}

func (s server) Records(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "hr")
	if !ok {
		return
	}
	var input StaffID
	if !read(w, r, &input) {
		return
	}
	if !s.personnelAccess(r, e, input.Employee) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	records, err := s.queries.HRRecords(r.Context(), int32(input.Employee))
	if err != nil {
		http.Error(w, "Records unavailable", http.StatusInternalServerError)
		return
	}
	result := Personnel{Records: []HRRecord{}}
	for _, entry := range records {
		result.Records = append(result.Records, HRRecord{
			Employee: input.Employee,
			Author:   entry.Name,
			Recorded: entry.Recorded.Time.Format(time.RFC3339),
			Note:     entry.Note,
		})
	}
	respond(w, result)
}

func (s server) AddRecord(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "hr")
	if !ok {
		return
	}
	var input HRRecord
	if !read(w, r, &input) {
		return
	}
	if !s.personnelAccess(r, e, input.Employee) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := database.New(tx)
	if !reserve(ctx, q, e.ID, "hr", input.Key) || q.AddRecord(ctx, database.AddRecordParams{
		EmployeeID: int32(input.Employee),
		Author:     e.ID,
		Note:       input.Note,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Record not added", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Services(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	if !can(e, "company") && !can(e, "leads") && !can(e, "projects") && !can(e, "proposals") {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	rows, err := s.queries.Services(r.Context(), can(e, "company"))
	if err != nil {
		http.Error(w, "Services unavailable", http.StatusInternalServerError)
		return
	}
	result := Services{Services: []Service{}}
	for _, row := range rows {
		result.Services = append(result.Services, Service{Id: int(row.ID), Name: row.Name, Active: row.Active})
	}
	respond(w, result)
}

func (s server) SaveService(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.employee(w, r, "company"); !ok {
		return
	}
	var input Service
	if !read(w, r, &input) {
		return
	}
	if input.Id == 0 {
		if s.queries.CreateService(r.Context(), input.Name) != nil {
			http.Error(w, "Check service name", http.StatusConflict)
			return
		}
	} else {
		if input.Id < 1 || input.Id > 2147483647 {
			http.Error(w, "Invalid service", http.StatusBadRequest)
			return
		}
		n, err := s.queries.SetService(r.Context(), database.SetServiceParams{ID: int32(input.Id), Active: input.Active})
		if err != nil || n != 1 {
			http.Error(w, "Reload services", http.StatusConflict)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

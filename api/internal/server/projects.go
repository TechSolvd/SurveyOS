package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func can(e database.CurrentEmployeeRow, permission string) bool {
	return e.Privileged || slices.Contains(e.Permissions, permission)
}

func officeAccess(e database.CurrentEmployeeRow, id int) bool {
	return id > 0 && id <= 2147483647 && (e.Privileged || slices.Contains(e.Offices, int32(id)))
}

func (s server) Work(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	ctx := r.Context()
	board := Board{Projects: []Project{}, Clients: []Client{}, Offices: []Office{}}
	offices, err := s.queries.Offices(ctx)
	if err != nil {
		http.Error(w, "Cannot load offices", http.StatusInternalServerError)
		return
	}
	for _, o := range offices {
		if officeAccess(e, int(o.ID)) {
			board.Offices = append(board.Offices, Office{
				Id:      int(o.ID),
				Version: int(o.Version),
				Name:    o.Name,
				Zone:    o.Zone,
				Address: o.Address,
			})
		}
	}
	if can(e, "clients") || can(e, "projects") || can(e, "proposals") {
		clients, err := s.queries.Clients(ctx, database.ClientsParams{Privileged: e.Privileged, Offices: e.Offices})
		if err != nil {
			http.Error(w, "Cannot load clients", http.StatusInternalServerError)
			return
		}
		for _, c := range clients {
			board.Clients = append(board.Clients, Client{
				Id:      int(c.ID),
				Office:  int(c.OfficeID),
				Company: c.Company,
				Name:    c.Name,
			})
		}
	}
	rows, err := s.queries.Projects(ctx, database.ProjectsParams{
		Privileged: e.Privileged,
		Offices:    e.Offices,
		Projects:   can(e, "projects"),
		Proposals:  can(e, "proposals"),
	})
	if err != nil {
		http.Error(w, "Cannot load projects", http.StatusInternalServerError)
		return
	}
	for _, row := range rows {
		job, p := row.Work, row.Site
		site := Site{
			Version:     int(p.Version),
			Office:      int(p.OfficeID),
			Client:      int(p.ClientID),
			Name:        p.Name,
			Service:     p.Service,
			Owner:       p.Owner,
			Address:     p.Address,
			City:        p.City,
			County:      p.County,
			State:       p.State,
			Zip:         p.Zip,
			Township:    p.Township,
			Parcel:      p.Parcel,
			TaxMap:      p.TaxMap,
			Subdivision: p.Subdivision,
			Lot:         p.Lot,
			Notes:       p.Notes,
		}
		project := Project{
			Id:       int(job.ID),
			Version:  int(job.Version),
			Client:   row.Client,
			Site:     site,
			Stage:    job.Stage,
			Previous: job.Previous,
			Created:  job.Created.Time.Format(time.RFC3339),
			Since:    job.StageSince.Time.Format(time.RFC3339),
		}
		if job.Stage != "Proposal" {
			project.Number = job.Number
		}
		if job.Proposed && can(e, "proposals") {
			project.Proposal = "P-" + job.Number
			project.Status = row.ProposalStatus
		}
		board.Projects = append(board.Projects, project)
	}
	respond(w, board)
}

func reserve(ctx context.Context, q *database.Queries, actor int32, operation, key string) bool {
	if key == "" || len(key) > 128 {
		return false
	}
	n, err := q.ReserveSubmission(ctx, database.ReserveSubmissionParams{Actor: actor, Operation: operation, Key: key})
	return err == nil && n == 1
}

func (s server) AddClient(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "clients")
	if !ok {
		return
	}
	var c ClientIntake
	if !read(w, r, &c) {
		return
	}
	if !officeAccess(e, c.Office) {
		http.Error(w, "Invalid office", http.StatusForbidden)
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
	if !reserve(ctx, q, e.ID, "client", c.Key) {
		http.Error(w, "Duplicate client submission", http.StatusConflict)
		return
	}
	id, err := q.AddClient(ctx, database.AddClientParams{
		OfficeID: int32(c.Office),
		Name:     c.Name,
		Company:  c.Company,
		Billing:  c.Billing,
	})
	if err != nil {
		http.Error(w, "Invalid client", http.StatusBadRequest)
		return
	}
	if c.Email != "" || c.Phone != "" || c.Contact != "" {
		err = q.AddContact(ctx, database.AddContactParams{
			ClientID:       id,
			Name:           c.Contact,
			Email:          c.Email,
			Phone:          c.Phone,
			PrimaryContact: true,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Client not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func nextNumber(ctx context.Context, q *database.Queries, year int) (string, error) {
	n, err := q.NextNumber(ctx, int32(year))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%02d%04d", year%100, n), nil
}

func (s server) CreateWork(w http.ResponseWriter, r *http.Request) {
	var in Intake
	if !read(w, r, &in) {
		return
	}
	permission, stage := "projects", "Research"
	if in.Proposed {
		permission, stage = "proposals", "Proposal"
	}
	e, ok := s.employee(w, r, permission)
	if !ok {
		return
	}
	p := in.Site
	if !officeAccess(e, p.Office) || p.Client <= 0 || p.Client > 2147483647 {
		http.Error(w, "Invalid office or client", http.StatusForbidden)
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
	if !reserve(ctx, q, e.ID, "work", in.Key) {
		http.Error(w, "Duplicate work submission", http.StatusConflict)
		return
	}
	site, err := q.AddSite(ctx, database.AddSiteParams{
		OfficeID:    int32(p.Office),
		ClientID:    int32(p.Client),
		Name:        p.Name,
		Service:     p.Service,
		Owner:       p.Owner,
		Address:     p.Address,
		City:        p.City,
		County:      p.County,
		State:       p.State,
		Zip:         p.Zip,
		Township:    p.Township,
		Parcel:      p.Parcel,
		TaxMap:      p.TaxMap,
		Subdivision: p.Subdivision,
		Lot:         p.Lot,
		Notes:       p.Notes,
	})
	if err != nil {
		http.Error(w, "Check site and ordering client", http.StatusBadRequest)
		return
	}
	number, err := nextNumber(ctx, q, time.Now().Year())
	if err != nil {
		http.Error(w, "Cannot allocate number", http.StatusConflict)
		return
	}
	id, err := q.CreateWork(ctx, database.CreateWorkParams{
		SiteID:   site,
		Number:   number,
		Proposed: in.Proposed,
		Stage:    stage,
	})
	if err == nil && in.Proposed {
		err = q.CreateProposal(ctx, id)
	}
	if err == nil && in.Lead != 0 {
		if !can(e, "leads") || in.Lead < 1 || in.Lead > 2147483647 || in.LeadVersion < 1 || in.LeadVersion > 2147483647 {
			http.Error(w, "Invalid lead", http.StatusForbidden)
			return
		}
		n, convertErr := q.ConvertLead(ctx, database.ConvertLeadParams{
			WorkID:   pgtype.Int4{Int32: id, Valid: true},
			ID:       int32(in.Lead),
			OfficeID: int32(p.Office),
			Version:  int32(in.LeadVersion),
		})
		if convertErr != nil || n != 1 {
			http.Error(w, "Check qualification and office", http.StatusConflict)
			return
		}
		if in.Proposed {
			err = q.ApplyEstimate(ctx, id)
		}
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Work not created", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Stage(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input ChangeStage
	if !read(w, r, &input) {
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
	row, err := q.GetWork(ctx, int32(input.Id))
	job := row.Work
	if err != nil || int(job.ID) != input.Id || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	target, previous := input.Stage, ""
	if target == "Completed" || target == "Cancelled" {
		pending, err := q.Outstanding(ctx, job.ID)
		if err != nil || !pending.Valid || pending.Bool {
			http.Error(w, "Resolve tasks and visits before closing", http.StatusConflict)
			return
		}
	}
	if target == "Archived" {
		pending, err := q.UnresolvedBilling(ctx, job.ID)
		if err != nil || pending {
			http.Error(w, "Resolve billing before archiving", http.StatusConflict)
			return
		}
	}
	valid := false
	switch job.Stage {
	case "Proposal":
	case "Archived":
		valid = target == job.Previous
	case "Cancelled", "Completed":
		valid = target == "Archived"
		previous = job.Stage
	case "Hold":
		valid = target == job.Previous || target == "Cancelled"
	default:
		valid = slices.Contains([]string{"Research", "Fieldwork", "Drafting", "Review", "Rework", "Delivery", "Hold", "Completed", "Cancelled"}, target)
		if target == "Hold" {
			previous = job.Stage
		}
	}
	if !valid || job.Stage == target || int(job.Version) != input.Version {
		http.Error(w, "Invalid or stale stage", http.StatusConflict)
		return
	}
	n, err := q.SetStage(ctx, database.SetStageParams{
		ID:       job.ID,
		Version:  job.Version,
		Stage:    target,
		Previous: previous,
	})
	details, jsonErr := json.Marshal(input)
	if err != nil || n != 1 || jsonErr != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "stage",
		RecordID: job.ID,
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Stage not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package server

import (
	"net/http"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func (s server) Account(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "clients")
	if !ok {
		return
	}
	var input ClientID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	client, err := s.queries.ClientAccount(ctx, int32(input.Client))
	if err != nil || int(client.ID) != input.Client || !officeAccess(e, int(client.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	result := Account{Version: int(client.Version), Name: client.Name, Company: client.Company, Contacts: []Contact{}, Links: []ContactLink{}}
	if can(e, "accounting") || can(e, "invoicing") {
		result.Billing = client.Billing
	}
	contacts, err := s.queries.Contacts(ctx, client.ID)
	if err != nil {
		http.Error(w, "Contacts unavailable", http.StatusInternalServerError)
		return
	}
	for _, c := range contacts {
		result.Contacts = append(result.Contacts, Contact{
			Version:    int(c.Version),
			Id:         int(c.ID),
			Client:     input.Client,
			Name:       c.Name,
			Phone:      c.Phone,
			Email:      c.Email,
			Primary:    c.PrimaryContact,
			Manager:    c.Manager,
			Accounting: c.Accounting,
		})
	}
	if can(e, "projects") {
		links, err := s.queries.ProjectContacts(ctx, client.ID)
		if err != nil {
			http.Error(w, "Project contacts unavailable", http.StatusInternalServerError)
			return
		}
		for _, l := range links {
			result.Links = append(result.Links, ContactLink{Work: int(l.WorkID), Contact: int(l.ContactID)})
		}
	}
	respond(w, result)
}

func (s server) AddContact(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "clients")
	if !ok {
		return
	}
	var c Contact
	if !read(w, r, &c) {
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
	client, err := q.ClientAccount(ctx, int32(c.Client))
	if err != nil || int(client.ID) != c.Client || !officeAccess(e, int(client.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if c.Id < 0 || c.Id > 2147483647 || c.Version < 0 || c.Version > 2147483647 {
		http.Error(w, "Invalid contact", http.StatusBadRequest)
		return
	}
	if c.Primary && q.ClearPrimary(ctx, database.ClearPrimaryParams{ClientID: client.ID, ID: int32(c.Id)}) != nil {
		http.Error(w, "Cannot change primary contact", http.StatusConflict)
		return
	}
	if c.Name == "" && c.Phone == "" && c.Email == "" {
		http.Error(w, "Provide a contact", http.StatusBadRequest)
		return
	}
	if c.Id == 0 {
		err = q.AddContact(ctx, database.AddContactParams{
			ClientID:       client.ID,
			Name:           c.Name,
			Email:          c.Email,
			Phone:          c.Phone,
			PrimaryContact: c.Primary,
			Accounting:     c.Accounting,
			Manager:        c.Manager,
		})
	} else {
		var n int64
		n, err = q.EditContact(ctx, database.EditContactParams{
			ID: int32(c.Id), Version: int32(c.Version), ClientID: client.ID,
			Name: c.Name, Phone: c.Phone, Email: c.Email,
			PrimaryContact: c.Primary, Manager: c.Manager, Accounting: c.Accounting,
		})
		if n != 1 {
			http.Error(w, "Reload the contact", http.StatusConflict)
			return
		}
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Duplicate or invalid contact", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Attach(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input ContactLink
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
	job, ok := activeWork(ctx, q, e, input.Work, false)
	if !ok {
		http.Error(w, "Check office and project stage", http.StatusForbidden)
		return
	}
	if !can(e, "clients") || input.Contact < 1 || input.Contact > 2147483647 {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	n, err := q.AttachContact(ctx, database.AttachContactParams{ID: job.Work.ID, ID_2: int32(input.Contact)})
	if n != 1 {
		http.Error(w, "Check client and contact", http.StatusConflict)
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) EditSite(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input SiteEdit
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
	job, ok := activeWork(ctx, q, e, input.Work, false)
	if !ok {
		http.Error(w, "Check office and project stage", http.StatusForbidden)
		return
	}
	p := input.Site
	if p.Version < 1 || p.Version > 2147483647 {
		http.Error(w, "Invalid version", http.StatusBadRequest)
		return
	}
	n, err := q.EditSite(ctx, database.EditSiteParams{
		ID:          job.Work.SiteID,
		Version:     int32(p.Version),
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
	if n != 1 {
		http.Error(w, "Reload site information", http.StatusConflict)
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) SaveClient(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.employee(w, r, "clients")
	if !ok {
		return
	}
	var input ClientEdit
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	client, err := s.queries.ClientAccount(ctx, int32(input.Id))
	if err != nil || int(client.ID) != input.Id || !officeAccess(actor, int(client.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if int(client.Version) != input.Version {
		http.Error(w, "Reload client", http.StatusConflict)
		return
	}
	n, err := s.queries.SaveClient(ctx, database.SaveClientParams{
		ID: client.ID, Version: client.Version, Name: input.Name, Company: input.Company,
		Billing: input.Billing, EditBilling: can(actor, "accounting") || can(actor, "invoicing"),
	})
	if err != nil || n != 1 {
		http.Error(w, "Client not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

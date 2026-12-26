package handler

import (
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type (
	clientForm struct {
		ID, Office, Revision              int
		Kind, Name, Email, Phone, Billing string
	}
	contactForm struct {
		Client                                                     int
		Name, Email, Phone                                         string
		Primary, Manager, Accounting, CompanyAccess, BillingAccess bool
	}
	siteForm struct {
		ID, Client, Revision                                                                                       int
		Name, Service, Owner, Address, City, County, State, Zip, Township, Parcel, TaxMap, Subdivision, Lot, Notes string
	}
	intakeForm struct {
		Site          int
		Kind, Source  string
		Fee, Reminder *string
	}
	followupForm struct {
		ID, Revision  int
		Status, Notes string
		Reminder      *string
	}
)

func (q request) officeAllowed(id int) bool { return q.Admin || slices.Contains(q.Offices, id) }
func (q request) clientOffice(client int) (int, error) {
	office, err := q.queries.ClientOffice(q, client)
	if err != nil {
		return 0, err
	}
	if !q.officeAllowed(office) {
		return 0, forbidden
	}
	return office, nil
}

func client(q request, f clientForm) (int, error) {
	if !q.officeAllowed(f.Office) {
		return 0, forbidden
	}
	var id int
	if f.ID == 0 {
		id, err := q.queries.CreateClient(q, repository.CreateClientParams{
			Office:  f.Office,
			Kind:    f.Kind,
			Name:    f.Name,
			Email:   f.Email,
			Phone:   f.Phone,
			Billing: f.Billing,
		})
		return id, err
	}
	id, err := q.queries.UpdateClient(q, repository.UpdateClientParams{
		Kind:     f.Kind,
		Name:     f.Name,
		Email:    f.Email,
		Phone:    f.Phone,
		Billing:  f.Billing,
		ID:       f.ID,
		Revision: f.Revision,
		Office:   f.Office,
	})
	return id, err
}

func contact(q request, f contactForm) (int, error) {
	if _, err := q.clientOffice(f.Client); err != nil {
		return 0, err
	}
	if f.Primary {
		if err := q.queries.ResetPrimary(q, f.Client); err != nil {
			return 0, err
		}
	}
	id, err := q.queries.CreateContact(q, repository.CreateContactParams{
		Client:        f.Client,
		Name:          f.Name,
		Email:         f.Email,
		Phone:         f.Phone,
		Primary:       f.Primary,
		Manager:       f.Manager,
		Accounting:    f.Accounting,
		CompanyAccess: f.CompanyAccess,
		BillingAccess: f.BillingAccess,
	})
	return id, err
}

func site(q request, f siteForm) (int, error) {
	if _, err := q.clientOffice(f.Client); err != nil {
		return 0, err
	}
	var id int
	if f.ID == 0 {
		id, err := q.queries.CreateSite(q, repository.CreateSiteParams{
			Client:      f.Client,
			Name:        f.Name,
			Service:     f.Service,
			Owner:       f.Owner,
			Address:     f.Address,
			City:        f.City,
			County:      f.County,
			State:       f.State,
			Zip:         f.Zip,
			Township:    f.Township,
			Parcel:      f.Parcel,
			TaxMap:      f.TaxMap,
			Subdivision: f.Subdivision,
			Lot:         f.Lot,
			Notes:       f.Notes,
		})
		return id, err
	}
	id, err := q.queries.UpdateSite(q, repository.UpdateSiteParams{
		Client:      f.Client,
		Name:        f.Name,
		Service:     f.Service,
		Owner:       f.Owner,
		Address:     f.Address,
		City:        f.City,
		County:      f.County,
		State:       f.State,
		Zip:         f.Zip,
		Township:    f.Township,
		Parcel:      f.Parcel,
		TaxMap:      f.TaxMap,
		Subdivision: f.Subdivision,
		Lot:         f.Lot,
		Notes:       f.Notes,
		ID:          f.ID,
		Revision:    f.Revision,
	})
	return id, err
}

func followup(q request, f followupForm) (int, error) {
	id, err := q.queries.UpdateLead(q, repository.UpdateLeadParams{
		Status:   f.Status,
		Reminder: f.Reminder,
		ID:       f.ID,
		Revision: f.Revision,
		Admin:    q.Admin,
		Offices:  q.Offices,
	})
	if err != nil {
		return 0, err
	}
	return id, q.queries.AddFollowup(q, repository.AddFollowupParams{
		ID:     id,
		Actor:  q.ID,
		Notes:  f.Notes,
		Status: f.Status,
	})
}

func intake(q request, f intakeForm) (int, error) {
	var client, id int
	var err error
	if client, err = q.queries.LockSite(q, f.Site); err != nil {
		return 0, err
	}
	office, err := q.clientOffice(client)
	if err != nil {
		return 0, err
	}
	if f.Kind == "Inquiry" {
		id, err = q.queries.CreateLead(q, repository.CreateLeadParams{
			Site:     f.Site,
			Source:   f.Source,
			Fee:      f.Fee,
			Reminder: f.Reminder,
		})
		return id, err
	}
	if f.Kind != "Proposal" && f.Kind != "Direct" {
		return 0, invalid("Choose proposal or direct work.")
	}
	var eligible bool
	eligible, err = q.queries.CanConvert(q, f.Site)
	if err != nil {
		return 0, err
	}
	if !eligible {
		return 0, invalid("Qualify the inquiry before conversion.")
	}
	if err = q.queries.ConvertLead(q, f.Site); err != nil {
		return 0, err
	}
	// Reserve one number for the lifetime of this work, even if it is rejected.
	id, err = q.queries.CreateProject(q, repository.CreateProjectParams{
		Site:     f.Site,
		Client:   client,
		Proposed: f.Kind == "Proposal",
		Office:   office,
	})
	if err != nil {
		return 0, err
	}
	if f.Kind == "Proposal" {
		if err = q.queries.CreateProposal(q, id); err != nil {
			return 0, err
		}
	}
	return id, q.record(id, f.Kind, f)
}

func (s Server) intakeRoutes(r chi.Router) {
	r.Get("/clients", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListClients(q, repository.ListClientsParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/clients", s.handle("operations", save(client)))
	r.Get("/contacts", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListContacts(q, repository.ListContactsParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/contacts", s.handle("operations", save(contact)))
	r.Get("/sites", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListSites(q, repository.ListSitesParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/sites", s.handle("operations", save(site)))
	r.Post("/intake", s.handle("operations", save(intake)))
	r.Post("/followups", s.handle("operations", save(followup)))
}

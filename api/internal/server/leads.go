package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) Leads(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "leads")
	if !ok {
		return
	}
	ctx := r.Context()
	leads, err := s.queries.Leads(ctx, database.LeadsParams{Privileged: e.Privileged, Offices: e.Offices})
	if err != nil {
		http.Error(w, "Cannot load leads", http.StatusInternalServerError)
		return
	}
	history, err := s.queries.Followups(ctx, database.FollowupsParams{Privileged: e.Privileged, Offices: e.Offices})
	if err != nil {
		http.Error(w, "Cannot load follow-ups", http.StatusInternalServerError)
		return
	}
	result := Inquiries{Leads: []Lead{}, History: []FollowUp{}}
	for _, l := range leads {
		estimate := ""
		if l.Estimate.Valid {
			estimate = strconv.FormatInt(l.Estimate.Int64, 10)
		}
		result.Leads = append(result.Leads, Lead{
			Id:       int(l.ID),
			Version:  int(l.Version),
			Office:   int(l.OfficeID),
			Prospect: l.Prospect,
			Email:    l.Email,
			Phone:    l.Phone,
			Source:   l.Source,
			Service:  l.Service,
			Property: l.Property,
			Parcel:   l.Parcel,
			Notes:    l.Notes,
			Reminder: dayString(l.Reminder),
			Estimate: estimate,
			Status:   l.Status,
			Work:     int(l.WorkID.Int32),
		})
	}
	for _, f := range history {
		result.History = append(result.History, FollowUp{
			Lead:     int(f.LeadID),
			Note:     f.Note,
			Employee: f.Name,
			Date:     f.Created.Time.Format(time.RFC3339),
			Reminder: dayString(f.Reminder),
			Status:   f.Status,
		})
	}
	respond(w, result)
}

func (s server) AddLead(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "leads")
	if !ok {
		return
	}
	var l Lead
	if !read(w, r, &l) {
		return
	}
	if !officeAccess(e, l.Office) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	amount, err := strconv.ParseInt(l.Estimate, 10, 64)
	if l.Estimate != "" && (err != nil || amount < 0 || amount > 9007199254740991) || l.Reminder != "" && !dateValue(l.Reminder).Valid {
		http.Error(w, "Check estimate and reminder", http.StatusBadRequest)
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
	if !reserve(ctx, q, e.ID, "lead", l.Key) {
		http.Error(w, "Duplicate lead", http.StatusConflict)
		return
	}
	err = q.AddLead(ctx, database.AddLeadParams{
		OfficeID: int32(l.Office),
		Prospect: l.Prospect,
		Email:    l.Email,
		Phone:    l.Phone,
		Source:   l.Source,
		Service:  l.Service,
		Property: l.Property,
		Parcel:   l.Parcel,
		Estimate: pgtype.Int8{Int64: amount, Valid: l.Estimate != ""},
		Notes:    l.Notes,
		Reminder: dateValue(l.Reminder),
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Lead not saved", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) FollowUp(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "leads")
	if !ok {
		return
	}
	var f FollowUp
	if !read(w, r, &f) {
		return
	}
	if f.Status == "Converted" || f.Lead < 1 || f.Lead > 2147483647 || f.Version < 1 || f.Version > 2147483647 || f.Reminder != "" && !dateValue(f.Reminder).Valid {
		http.Error(w, "Invalid follow-up", http.StatusBadRequest)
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
	office, err := q.UpdateLead(ctx, database.UpdateLeadParams{
		ID:       int32(f.Lead),
		Version:  int32(f.Version),
		Status:   f.Status,
		Reminder: dateValue(f.Reminder),
	})
	if err != nil || !officeAccess(e, int(office)) {
		http.Error(w, "Cannot update lead", http.StatusConflict)
		return
	}
	err = q.FollowUp(ctx, database.FollowUpParams{
		LeadID:     int32(f.Lead),
		EmployeeID: e.ID,
		Status:     f.Status,
		Note:       f.Note,
		Reminder:   dateValue(f.Reminder),
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Follow-up not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func (s server) Updates(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	row, err := s.queries.GetWork(ctx, int32(input.Id))
	if err != nil || int(row.Work.ID) != input.Id || row.Work.Stage == "Proposal" || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	updates, err := s.queries.CustomerUpdates(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "Updates unavailable", http.StatusInternalServerError)
		return
	}
	result := Updates{Updates: []CustomerUpdate{}}
	for _, u := range updates {
		result.Updates = append(result.Updates, CustomerUpdate{
			Id:       int(u.ID),
			Work:     input.Id,
			Status:   u.Status,
			Message:  u.Message,
			Recorded: u.Recorded.Time.Format(time.RFC3339),
			Visible:  u.Visible,
		})
	}
	respond(w, result)
}

func (s server) SaveUpdate(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input CustomerUpdate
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
	if input.Id < 0 || input.Id > 2147483647 {
		http.Error(w, "Invalid update", http.StatusBadRequest)
		return
	}
	id := int32(input.Id)
	if id == 0 {
		if !reserve(ctx, q, e.ID, "update", input.Key) {
			http.Error(w, "Duplicate update", http.StatusConflict)
			return
		}
		id, err = q.AddUpdate(ctx, database.AddUpdateParams{
			WorkID:  job.Work.ID,
			Author:  e.ID,
			Status:  input.Status,
			Message: input.Message,
			Visible: input.Visible,
		})
	} else {
		var n int64
		n, err = q.ShareUpdate(ctx, database.ShareUpdateParams{WorkID: job.Work.ID, ID: id, Visible: input.Visible})
		if n != 1 {
			http.Error(w, "Reload updates", http.StatusConflict)
			return
		}
	}
	if err != nil {
		http.Error(w, "Invalid update", http.StatusBadRequest)
		return
	}
	details, err := json.Marshal(Visibility{Work: input.Work, Id: int(id), Visible: input.Visible})
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{Actor: e.ID, Action: "customer update", RecordID: id, Details: details})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) ShareVisit(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "scheduling")
	if !ok {
		return
	}
	var input Visibility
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
	if input.Id < 1 || input.Id > 2147483647 || !can(e, "projects") {
		http.Error(w, "Invalid selection", http.StatusForbidden)
		return
	}
	n, err := q.ShareVisit(ctx, database.ShareVisitParams{
		WorkID:          job.Work.ID,
		ID:              int32(input.Id),
		CustomerVisible: input.Visible,
	})
	if err != nil || n != 1 {
		http.Error(w, "Check selection", http.StatusConflict)
		return
	}
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{
			Actor:    e.ID,
			Action:   "ShareVisit",
			RecordID: int32(input.Id),
			Details:  details,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) ShareDeliverable(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "documents")
	if !ok {
		return
	}
	var input Visibility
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
	if input.Id < 1 || input.Id > 2147483647 || !can(e, "projects") {
		http.Error(w, "Invalid selection", http.StatusForbidden)
		return
	}
	n, err := q.ShareDeliverable(ctx, database.ShareDeliverableParams{
		WorkID:          job.Work.ID,
		ID:              int32(input.Id),
		CustomerVisible: input.Visible,
	})
	if err != nil || n != 1 {
		http.Error(w, "Check selection", http.StatusConflict)
		return
	}
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{
			Actor:    e.ID,
			Action:   "ShareDeliverable",
			RecordID: int32(input.Id),
			Details:  details,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

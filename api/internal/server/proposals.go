package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) Proposal(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "proposals")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	row, err := s.queries.GetWork(ctx, int32(input.Id))
	if err != nil || int(row.Work.ID) != input.Id || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	rows, err := s.queries.Proposals(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "Cannot load proposals", http.StatusInternalServerError)
		return
	}
	result := ProposalList{Proposals: []Proposal{}, Revisions: []Proposal{}}
	for _, p := range rows {
		number := row.Work.Number
		if p.ChangeNumber.Valid {
			number = p.ChangeNumber.String
		}
		item := Proposal{
			Id:          int(p.ID),
			Work:        input.Id,
			Number:      "P-" + number,
			Version:     int(p.Version),
			Scope:       p.Scope,
			Assumptions: p.Assumptions,
			Exclusions:  p.Exclusions,
			Status:      p.Status,
			Fee:         int(p.Fee),
			Timeline:    p.Timeline,
			Deposit:     p.Deposit,
			Notes:       p.Notes,
			DecisionBy:  p.DecisionBy,
			Evidence:    p.Evidence,
		}
		if p.DecisionDate.Valid {
			item.DecisionDate = p.DecisionDate.Time.Format(time.DateOnly)
		}
		result.Proposals = append(result.Proposals, item)
	}
	history, err := s.queries.ProposalHistory(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "History unavailable", http.StatusInternalServerError)
		return
	}
	for _, details := range history {
		var revision Proposal
		if json.Unmarshal(details, &revision) != nil {
			http.Error(w, "Invalid revision", http.StatusInternalServerError)
			return
		}
		result.Revisions = append(result.Revisions, revision)
	}
	respond(w, result)
}

func (s server) SaveProposal(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "proposals")
	if !ok {
		return
	}
	var p Proposal
	if !read(w, r, &p) {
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
	row, err := q.GetWork(ctx, int32(p.Work))
	job := row.Work
	if err != nil || int(job.ID) != p.Work || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	current, err := q.Proposal(ctx, database.ProposalParams{WorkID: job.ID, ID: int32(p.Id)})
	if err != nil || int(current.ID) != p.Id || current.Status == "Accepted" || current.Status == "Rejected" || int(current.Version) != p.Version || job.Stage == "Archived" || job.Stage == "Cancelled" || job.Stage == "Completed" || job.Stage == "Hold" {
		http.Error(w, "Closed or stale proposal", http.StatusConflict)
		return
	}
	p.Number = "P-" + job.Number
	if current.ChangeNumber.Valid {
		p.Number = "P-" + current.ChangeNumber.String
	}
	var date pgtype.Date
	switch p.Status {
	case "Draft", "Sent":
		p.DecisionBy, p.DecisionDate, p.Evidence = "", "", ""
	case "Accepted", "Rejected":
		day, err := time.Parse(time.DateOnly, p.DecisionDate)
		if err != nil || strings.TrimSpace(p.DecisionBy) == "" || strings.TrimSpace(p.Evidence) == "" {
			http.Error(w, "Provide the customer decision and supporting evidence", http.StatusBadRequest)
			return
		}
		date = pgtype.Date{Time: day, Valid: true}
		if p.Status == "Accepted" && !current.ChangeNumber.Valid {
			job.Stage = "Research"
		}
	default:
		http.Error(w, "Unknown proposal status", http.StatusBadRequest)
		return
	}
	if p.Fee < 0 || p.Fee > 9007199254740991 {
		http.Error(w, "Invalid fee", http.StatusBadRequest)
		return
	}
	err = q.SaveProposal(ctx, database.SaveProposalParams{
		ID:           current.ID,
		Status:       p.Status,
		Scope:        p.Scope,
		Assumptions:  p.Assumptions,
		Exclusions:   p.Exclusions,
		Fee:          int64(p.Fee),
		Timeline:     p.Timeline,
		Deposit:      p.Deposit,
		Notes:        p.Notes,
		DecisionBy:   p.DecisionBy,
		Evidence:     p.Evidence,
		DecisionDate: date,
	})
	if err != nil {
		http.Error(w, "Proposal not saved", http.StatusBadRequest)
		return
	}
	if !current.ChangeNumber.Valid && p.Status == "Accepted" {
		n, err := q.SetStage(ctx, database.SetStageParams{ID: job.ID, Version: job.Version, Stage: job.Stage})
		if err != nil || n != 1 {
			http.Error(w, "Activation failed", http.StatusConflict)
			return
		}
	}
	details, jsonErr := json.Marshal(p)
	if jsonErr != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "proposal",
		RecordID: job.ID,
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Proposal not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) ChangeOrder(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "proposals")
	if !ok {
		return
	}
	var input ChangeOrder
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
	if !reserve(ctx, q, e.ID, "change order", input.Key) {
		http.Error(w, "Duplicate change order", http.StatusConflict)
		return
	}
	number, err := nextNumber(ctx, q, time.Now().Year())
	if err == nil {
		err = q.ChangeOrder(ctx, database.ChangeOrderParams{
			WorkID:       job.Work.ID,
			ChangeNumber: pgtype.Text{String: number, Valid: true},
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) History(w http.ResponseWriter, r *http.Request) {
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
	events, err := s.queries.StageHistory(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "History unavailable", http.StatusInternalServerError)
		return
	}
	result := History{Events: []StageEvent{}}
	for _, event := range events {
		var change ChangeStage
		if json.Unmarshal(event.Details, &change) != nil {
			http.Error(w, "History unavailable", http.StatusInternalServerError)
			return
		}
		result.Events = append(result.Events, StageEvent{
			Stage:    change.Stage,
			Date:     event.Occurred.Time.Format(time.RFC3339),
			Employee: event.Name,
		})
	}
	respond(w, result)
}

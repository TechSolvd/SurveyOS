package server

import (
	"encoding/json"
	"net/http"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func (s server) RecordTime(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "time")
	if !ok {
		return
	}
	var t TimeEntry
	if !read(w, r, &t) {
		return
	}
	if t.Minutes < 1 || t.Minutes > 1440 || t.Id < 0 || t.Id > 2147483647 || t.Version < 0 || t.Version > 2147483647 {
		http.Error(w, "Invalid time entry", http.StatusBadRequest)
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
	row, err := q.GetWork(ctx, int32(t.Work))
	if err != nil || int(row.Work.ID) != t.Work || !officeAccess(e, int(row.OfficeID)) || row.Work.Stage == "Proposal" {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	t.Employee = int(e.ID)
	var id int32
	if t.Id == 0 {
		if !activeStage(row.Work.Stage) {
			http.Error(w, "New time requires active work", http.StatusForbidden)
			return
		}
		if !reserve(ctx, q, e.ID, "time", t.Key) {
			http.Error(w, "Duplicate time entry", http.StatusConflict)
			return
		}
		id, err = q.RecordTime(ctx, database.RecordTimeParams{
			WorkID:     row.Work.ID,
			EmployeeID: e.ID,
			Activity:   t.Activity,
			Day:        dateValue(t.Day),
			Billable:   t.Billable,
			Minutes:    int32(t.Minutes),
		})
	} else {
		id, err = q.CorrectTime(ctx, database.CorrectTimeParams{
			WorkID:     row.Work.ID,
			EmployeeID: e.ID,
			Activity:   t.Activity,
			Day:        dateValue(t.Day),
			Billable:   t.Billable,
			Minutes:    int32(t.Minutes),
			ID:         int32(t.Id),
			Version:    int32(t.Version),
		})
	}
	if err != nil {
		http.Error(w, "Invalid or stale entry", http.StatusConflict)
		return
	}
	t.Id = int(id)
	t.Key = ""
	details, err := json.Marshal(t)
	if err != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "record time",
		RecordID: id,
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Time not recorded", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) MyTime(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "time")
	if !ok {
		return
	}
	rows, err := s.queries.MyTime(r.Context(), database.MyTimeParams{
		EmployeeID: e.ID,
		Privileged: e.Privileged,
		Offices:    e.Offices,
	})
	if err != nil {
		http.Error(w, "Time unavailable", http.StatusInternalServerError)
		return
	}
	result := Timesheet{Entries: []Hours{}}
	for _, t := range rows {
		result.Entries = append(result.Entries, Hours{
			Id:       int(t.ID),
			Number:   t.Number,
			Activity: t.Activity,
			Minutes:  int(t.Minutes),
			Billable: t.Billable,
			Day:      dayString(t.Day),
		})
	}
	respond(w, result)
}

func (s server) TimeHistory(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "time")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	job, err := s.queries.GetWork(ctx, int32(input.Id))
	if err != nil || int(job.Work.ID) != input.Id || !officeAccess(e, int(job.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	rows, err := s.queries.TimeHistory(ctx, database.TimeHistoryParams{
		WorkID:     job.Work.ID,
		EmployeeID: e.ID,
		AllStaff:   can(e, "performance"),
	})
	if err != nil {
		http.Error(w, "Time history unavailable", http.StatusInternalServerError)
		return
	}
	result := Corrections{History: []TimeEntry{}}
	for _, row := range rows {
		var entry TimeEntry
		if json.Unmarshal(row.Details, &entry) != nil {
			http.Error(w, "Time history unavailable", http.StatusInternalServerError)
			return
		}
		result.History = append(result.History, entry)
	}
	respond(w, result)
}

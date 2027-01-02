package server

import (
	"net/http"
	"strconv"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) Performance(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "performance")
	if !ok {
		return
	}
	report, err := s.queries.Performance(r.Context(), database.PerformanceParams{
		Offices:    e.Offices,
		Privileged: e.Privileged,
	})
	if err != nil {
		http.Error(w, "Report unavailable", http.StatusInternalServerError)
		return
	}
	respond(w, Report{
		Active:   int(report.Active),
		Pipeline: int(report.Pipeline),
		Accepted: int(report.Accepted),
		Invoiced: int(report.Invoiced),
		Received: int(report.Received),
		Minutes:  int(report.Minutes),
	})
}

func (s server) Remember(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	row, err := s.queries.GetWork(r.Context(), int32(input.Id))
	if err != nil || int(row.Work.ID) != input.Id || !officeAccess(e, int(row.OfficeID)) || row.Work.Stage == "Proposal" {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if s.queries.Remember(r.Context(), database.RememberParams{EmployeeID: e.ID, WorkID: row.Work.ID}) != nil {
		http.Error(w, "Recent project not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func dayString(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format(time.DateOnly)
}

func countString(n pgtype.Int4) string {
	if !n.Valid {
		return ""
	}
	return strconv.Itoa(int(n.Int32))
}

func (s server) Dashboard(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	ctx := r.Context()
	q := s.queries
	dashboard := Dashboard{
		Recent:   []int{},
		Assigned: []int{},
		Visits:   []Visit{},
		Tasks:    []Task{},
		Progress: []Progress{},
	}
	rows, err := q.ProjectProgress(ctx, database.ProjectProgressParams{Privileged: e.Privileged, Offices: e.Offices})
	if err != nil {
		http.Error(w, "Cannot load progress", http.StatusInternalServerError)
		return
	}
	visible := map[int32]bool{}
	for _, p := range rows {
		visible[p.WorkID] = true
		dashboard.Progress = append(dashboard.Progress, Progress{
			Work:             int(p.WorkID),
			Version:          int(p.Version),
			EstimatedMinutes: countString(p.EstimatedMinutes),
			EstimatedPoints:  countString(p.EstimatedPoints),
			CollectedPoints:  countString(p.CollectedPoints),
			Start:            dayString(p.StartDate),
			Completion:       dayString(p.CompletionDate),
			Target:           dayString(p.TargetDate),
			Actual:           int(p.Actual),
		})
	}
	recent, err := q.Recent(ctx, e.ID)
	if err != nil {
		http.Error(w, "Cannot load recent work", http.StatusInternalServerError)
		return
	}
	for _, id := range recent {
		if visible[id] && len(dashboard.Recent) < 10 {
			dashboard.Recent = append(dashboard.Recent, int(id))
		}
	}
	assigned, err := q.MyAssignments(ctx, e.ID)
	if err != nil {
		http.Error(w, "Cannot load assignments", http.StatusInternalServerError)
		return
	}
	for _, id := range assigned {
		if visible[id] {
			dashboard.Assigned = append(dashboard.Assigned, int(id))
		}
	}
	tasks, err := q.MyTasks(ctx, e.ID)
	if err != nil {
		http.Error(w, "Cannot load tasks", http.StatusInternalServerError)
		return
	}
	for _, t := range tasks {
		if visible[t.WorkID] {
			dashboard.Tasks = append(dashboard.Tasks, Task{
				Work:        int(t.WorkID),
				Id:          int(t.ID),
				Description: t.Description,
				Due:         dayString(t.Due),
				Status:      t.Status,
				Employee:    int(e.ID),
			})
		}
	}
	if can(e, "scheduling") {
		visits, err := q.MyVisits(ctx, e.ID)
		if err != nil {
			http.Error(w, "Cannot load appointments", http.StatusInternalServerError)
			return
		}
		for _, v := range visits {
			if visible[v.WorkID] {
				dashboard.Visits = append(dashboard.Visits, Visit{
					Work:     int(v.WorkID),
					Id:       int(v.ID),
					Activity: v.Activity,
					Starts:   v.Starts.Time.Format(time.RFC3339),
					Ends:     v.Ends.Time.Format(time.RFC3339),
					Status:   v.Status,
					Crew:     []int{int(e.ID)},
				})
			}
		}
	}
	respond(w, dashboard)
}

func (s server) SaveProgress(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var p Progress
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
	job, ok := activeWork(ctx, q, e, p.Work, false)
	if !ok || p.Version < 0 || p.Version > 2147483647 {
		http.Error(w, "Progress unavailable", http.StatusForbidden)
		return
	}
	values := database.SaveProgressParams{
		WorkID:         job.Work.ID,
		Expected:       int32(p.Version),
		StartDate:      dateValue(p.Start),
		CompletionDate: dateValue(p.Completion),
		TargetDate:     dateValue(p.Target),
	}
	if p.Start != "" && !values.StartDate.Valid || p.Completion != "" && !values.CompletionDate.Valid || p.Target != "" && !values.TargetDate.Valid {
		http.Error(w, "Invalid dates", http.StatusBadRequest)
		return
	}
	for _, field := range []struct {
		input  string
		number *pgtype.Int4
	}{{p.EstimatedMinutes, &values.EstimatedMinutes}, {p.EstimatedPoints, &values.EstimatedPoints}, {p.CollectedPoints, &values.CollectedPoints}} {
		if field.input != "" {
			n, err := strconv.ParseInt(field.input, 10, 32)
			if err != nil || n < 0 {
				http.Error(w, "Invalid estimate", http.StatusBadRequest)
				return
			}
			*field.number = pgtype.Int4{Int32: int32(n), Valid: true}
		}
	}
	n, err := q.SaveProgress(ctx, values)
	if err != nil || n != 1 || tx.Commit(ctx) != nil {
		http.Error(w, "Reload progress", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

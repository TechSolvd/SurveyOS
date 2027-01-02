package server

import (
	"context"
	"net/http"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func dateValue(value string) pgtype.Date {
	day, err := time.Parse(time.DateOnly, value)
	return pgtype.Date{Time: day, Valid: err == nil}
}

func activeWork(ctx context.Context, q *database.Queries, e database.CurrentEmployeeRow, id int, cancel bool) (database.GetWorkRow, bool) {
	row, err := q.GetWork(ctx, int32(id))
	if err != nil || int(row.Work.ID) != id || !officeAccess(e, int(row.OfficeID)) {
		return row, false
	}
	return row, activeStage(row.Work.Stage) || (cancel && row.Work.Stage == "Hold")
}

func activeStage(stage string) bool {
	switch stage {
	case "Research", "Fieldwork", "Drafting", "Review", "Rework", "Delivery":
		return true
	}
	return false
}

func member(ctx context.Context, q *database.Queries, office int32, id int) bool {
	staff, err := q.AvailableStaff(ctx, office)
	if err != nil {
		return false
	}
	for _, person := range staff {
		if int(person.ID) == id {
			return true
		}
	}
	return false
}

func (s server) Activity(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	q := s.queries
	row, err := q.GetWork(ctx, int32(input.Id))
	id := row.Work.ID
	if err != nil || int(id) != input.Id || row.Work.Stage == "Proposal" || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	result := Activity{
		Employees:   []StaffOption{},
		Tasks:       []Task{},
		Assignments: []Assignment{},
		Visits:      []Visit{},
		Times:       []TimeEntry{},
	}
	staff, err := q.AvailableStaff(ctx, row.OfficeID)
	if err != nil {
		http.Error(w, "Cannot load team", http.StatusInternalServerError)
		return
	}
	names := map[int32]string{}
	for _, person := range staff {
		names[person.ID] = person.Name
	}
	assignments, err := q.Assignments(ctx, id)
	if err != nil {
		http.Error(w, "Cannot load assignments", http.StatusInternalServerError)
		return
	}
	for _, a := range assignments {
		names[a.EmployeeID] = a.Name
		result.Assignments = append(result.Assignments, Assignment{
			Work:           input.Id,
			Employee:       int(a.EmployeeID),
			Responsibility: a.Responsibility,
		})
	}
	tasks, err := q.Tasks(ctx, id)
	if err != nil {
		http.Error(w, "Cannot load tasks", http.StatusInternalServerError)
		return
	}
	for _, t := range tasks {
		names[t.EmployeeID] = t.Name
		result.Tasks = append(result.Tasks, Task{
			Work:        input.Id,
			Id:          int(t.ID),
			Employee:    int(t.EmployeeID),
			Description: t.Description,
			Due:         t.Due.Time.Format(time.DateOnly),
			Status:      t.Status,
		})
	}
	if can(e, "scheduling") {
		visits, err := q.Visits(ctx, id)
		if err != nil {
			http.Error(w, "Cannot load visits", http.StatusInternalServerError)
			return
		}
		for _, v := range visits {
			result.Visits = append(result.Visits, Visit{
				Visible:  v.CustomerVisible,
				Work:     input.Id,
				Id:       int(v.ID),
				Crew:     []int{},
				Activity: v.Activity,
				Names:    v.Names,
				Starts:   v.Starts.Time.Format(time.RFC3339),
				Ends:     v.Ends.Time.Format(time.RFC3339),
				Status:   v.Status,
			})
		}
	}
	if can(e, "time") {
		times, err := q.Times(ctx, database.TimesParams{WorkID: id, EmployeeID: e.ID, AllStaff: can(e, "performance")})
		if err != nil {
			http.Error(w, "Cannot load time", http.StatusInternalServerError)
			return
		}
		for _, t := range times {
			names[t.EmployeeID] = t.Name
			result.Times = append(result.Times, TimeEntry{
				Work:     input.Id,
				Id:       int(t.ID),
				Employee: int(t.EmployeeID),
				Activity: t.Activity,
				Day:      t.Day.Time.Format(time.DateOnly),
				Minutes:  int(t.Minutes),
				Billable: t.Billable,
				Version:  int(t.Version),
			})
		}
	}
	for id, name := range names {
		result.Employees = append(result.Employees, StaffOption{Id: int(id), Name: name})
	}
	respond(w, result)
}

func (s server) Assign(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var a Assignment
	if !read(w, r, &a) {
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
	job, ok := activeWork(ctx, q, e, a.Work, false)
	if !ok || !member(ctx, q, job.OfficeID, a.Employee) {
		http.Error(w, "Invalid assignment", http.StatusForbidden)
		return
	}
	if q.Assign(ctx, database.AssignParams{
		WorkID:         job.Work.ID,
		EmployeeID:     int32(a.Employee),
		Responsibility: a.Responsibility,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check assignment", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) AddTask(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var t Task
	if !read(w, r, &t) {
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
	job, ok := activeWork(ctx, q, e, t.Work, false)
	if !ok || !member(ctx, q, job.OfficeID, t.Employee) {
		http.Error(w, "Invalid assignment", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "task", t.Key) || q.AddTask(ctx, database.AddTaskParams{
		WorkID:      job.Work.ID,
		EmployeeID:  int32(t.Employee),
		Description: t.Description,
		Due:         dateValue(t.Due),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check task details", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) CloseTask(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var t Outcome
	if !read(w, r, &t) {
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
	job, ok := activeWork(ctx, q, e, t.Work, t.Status == "Cancelled")
	if !ok || t.Id < 1 || t.Id > 2147483647 || t.Status == "Open" {
		http.Error(w, "Invalid task", http.StatusForbidden)
		return
	}
	n, err := q.CloseTask(ctx, database.CloseTaskParams{WorkID: job.Work.ID, ID: int32(t.Id), Status: t.Status})
	if err != nil || n != 1 || tx.Commit(ctx) != nil {
		http.Error(w, "Cannot close task", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Unassign(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "projects")
	if !ok {
		return
	}
	var input Assignment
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
	if input.Employee < 1 || input.Employee > 2147483647 {
		http.Error(w, "Invalid employee", http.StatusBadRequest)
		return
	}
	n, err := q.Unassign(ctx, database.UnassignParams{
		WorkID: job.Work.ID, EmployeeID: int32(input.Employee), Responsibility: input.Responsibility,
	})
	if n != 1 {
		http.Error(w, "Reload assignments", http.StatusConflict)
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

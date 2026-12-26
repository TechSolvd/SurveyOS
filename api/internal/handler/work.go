package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type (
	assignmentForm struct {
		Employee       int
		Responsibility string
		Remove         bool
	}
	taskForm struct {
		ID, Employee        int
		Description, Status string
		Due                 *string
	}
	progressForm struct {
		Revision          int
		Deadline, Hours   *string
		Points, Collected *int
	}
	updateForm struct {
		Status, Body string
		Visible      bool
	}
)

func (q request) member(employee, office int) error {
	ok, err := q.queries.IsMember(q, repository.IsMemberParams{
		Employee: employee,
		Office:   office,
	})
	if err != nil {
		return err
	}
	if !ok {
		return invalid("Select an active employee in this office.")
	}
	return nil
}

func assign(q request, f assignmentForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() {
		return 0, conflict
	}
	if f.Remove {
		err = q.queries.RemoveAssignment(q, repository.RemoveAssignmentParams{
			Project:        p.ID,
			Employee:       f.Employee,
			Responsibility: f.Responsibility,
		})
	} else {
		if err = q.member(f.Employee, p.Office); err != nil {
			return 0, err
		}
		err = q.queries.Assign(q, repository.AssignParams{
			Project:        p.ID,
			Employee:       f.Employee,
			Responsibility: f.Responsibility,
		})
	}
	if err != nil {
		return 0, err
	}
	return p.ID, q.record(p.ID, "Assignment changed", f)
}

func task(q request, f taskForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() && (!p.Held || f.ID == 0 || f.Status != "Cancelled") {
		return 0, invalid("Production paused or closed.")
	}
	if f.ID == 0 {
		if err = q.member(f.Employee, p.Office); err != nil {
			return 0, err
		}
		f.ID, err = q.queries.CreateTask(q, repository.CreateTaskParams{
			Project:     p.ID,
			Employee:    f.Employee,
			Description: f.Description,
			Due:         f.Due,
		})
		f.Status = "Open"
	} else {
		f.ID, err = q.queries.ResolveTask(q, repository.ResolveTaskParams{
			Status:  f.Status,
			ID:      f.ID,
			Project: p.ID,
		})
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.record(p.ID, "Task "+f.Status, f)
}

func progress(q request, f progressForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() {
		return 0, conflict
	}
	p.ID, err = q.queries.UpdateProgress(q, repository.UpdateProgressParams{
		Deadline:  f.Deadline,
		Hours:     f.Hours,
		Points:    f.Points,
		Collected: f.Collected,
		Project:   p.ID,
		Revision:  f.Revision,
	})
	if err != nil {
		return 0, err
	}
	return p.ID, q.record(p.ID, "Progress updated", f)
}

func (s Server) workRoutes(r chi.Router) {
	r.Get("/directory", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListDirectory(q, repository.ListDirectoryParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Get("/tasks", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListTasks(q, repository.ListTasksParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Get("/assignments", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListAssignments(q, repository.ListAssignmentsParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/projects/{id}/assignments", s.handle("operations", save(assign)))
	r.Post("/projects/{id}/tasks", s.handle("operations", save(task)))
	r.Post("/projects/{id}/progress", s.handle("operations", save(progress)))
	r.Post("/projects/{id}/updates", s.handle("operations", save(func(q request, f updateForm) (int, error) {
		p, err := q.project()
		if err != nil {
			return 0, err
		}
		if err = q.queries.CreateUpdate(q, repository.CreateUpdateParams{
			Project: p.ID,
			Status:  f.Status,
			Body:    f.Body,
			Visible: f.Visible,
		}); err != nil {
			return 0, err
		}
		return p.ID, q.record(p.ID, "Customer update", f)
	})))
}

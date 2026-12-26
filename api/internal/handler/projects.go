package handler

import (
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type project repository.LockProjectRow

func (q request) project() (project, error) {
	row, err := q.queries.LockProject(q, q.pathID())
	p := project(row)
	if err == nil && !q.officeAllowed(p.Office) {
		return p, forbidden
	}
	return p, err
}

func (p project) active() bool {
	return !p.Archived && !p.Held && p.Stage != "Completed" && p.Stage != "Cancelled" && p.Stage != "Proposed" && p.Stage != "Rejected"
}

func (q request) record(project int, action string, details any) error {
	return q.queries.RecordHistory(q, repository.RecordHistoryParams{
		Project: project,
		Actor:   q.ID,
		Action:  action,
		Details: details,
	})
}

func (q request) pathID() int { id, _ := strconv.Atoi(chi.URLParam(q.r, "id")); return id }

func (s Server) projectRoutes(r chi.Router) {
	r.Post("/projects/{id}/stage", s.handle("operations", save(transition)))
	r.Get("/projects", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListProjects(q, repository.ListProjectsParams{
			Admin:   q.Admin,
			Offices: q.Offices,
			Actor:   q.ID,
		})
	}))
	r.Post("/projects/{id}/view", s.handle("operations", func(q request) (any, error) {
		return nil, q.queries.RecordView(q, repository.RecordViewParams{
			Actor:   q.ID,
			Project: q.pathID(),
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
}

type transitionForm = Transition

func transition(q request, f transitionForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if p.Revision != f.Revision {
		return 0, conflict
	}
	// Holds and archives are flags so resume and restore retain the prior stage.
	switch {
	case f.Stage == "Restore" && p.Archived:
		err = q.queries.RestoreProject(q, p.ID)
	case f.Stage == "Archive" && !p.Archived && (p.Stage == "Completed" || p.Stage == "Cancelled"):
		var unresolved bool
		if unresolved, err = q.queries.BillingUnresolved(q, p.ID); err != nil {
			return 0, err
		}
		if unresolved {
			return 0, invalid("Resolve draft invoices and balances before archiving.")
		}
		err = q.queries.ArchiveProject(q, p.ID)
	case f.Stage == "Hold" && p.active(), f.Stage == "Resume" && p.Held:
		err = q.queries.ToggleHold(q, p.ID)
	case p.active() || p.Held && f.Stage == "Cancelled":
		closing := f.Stage == "Completed" || f.Stage == "Cancelled"
		if closing {
			var outstanding bool
			outstanding, err = q.queries.HasOpenWork(q, p.ID)
			if err != nil {
				return 0, err
			}
			if outstanding {
				return 0, invalid("Complete or cancel open tasks and appointments first.")
			}
		} else if !slices.Contains([]string{"Research", "Fieldwork", "Drafting", "Review", "Rework", "Delivery"}, f.Stage) {
			return 0, conflict
		}
		err = q.queries.ChangeStage(q, repository.ChangeStageParams{
			Stage:   f.Stage,
			Closing: closing,
			Project: p.ID,
		})
	default:
		return 0, conflict
	}
	if err != nil {
		return 0, err
	}
	return p.ID, q.record(p.ID, f.Stage, f)
}

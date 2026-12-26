package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type effortForm struct {
	Worked, Activity, Hours, Notes string
	Billable                       bool
	Replaces                       *int
}

func effort(q request, f effortForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if f.Replaces != nil {
		_, err = q.queries.FindEntry(q, repository.FindEntryParams{
			Actor:    q.ID,
			Project:  p.ID,
			Replaces: f.Replaces,
		})
		if err != nil {
			return 0, err
		}
	} else if !p.active() {
		return 0, conflict
	}
	// Keep the original entry. Only the final correction contributes to totals.
	var id int
	id, err = q.queries.RecordTime(q, repository.RecordTimeParams{
		Project:  p.ID,
		Actor:    q.ID,
		Worked:   f.Worked,
		Activity: f.Activity,
		Hours:    f.Hours,
		Billable: f.Billable,
		Notes:    f.Notes,
		Replaces: f.Replaces,
	})
	return id, err
}

func (s Server) timeRoutes(r chi.Router) {
	r.Get("/time", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListTime(q, repository.ListTimeParams{
			Admin:   q.Admin,
			Offices: q.Offices,
			AllTime: q.can("project_time"),
			Actor:   q.ID,
		})
	}))
	r.Post("/projects/{id}/time", s.handle("operations", save(effort)))
}

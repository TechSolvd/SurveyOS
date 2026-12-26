package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type visitForm struct {
	ID                                       int
	Crew                                     []int
	Activity, Location, Starts, Ends, Status string
	Visible                                  bool
}

func visit(q request, f visitForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() && (!p.Held || f.ID == 0 || f.Status != "Cancelled") {
		return 0, invalid("Production paused or closed.")
	}
	if f.ID == 0 {
		f.ID, err = q.queries.ScheduleVisit(q, repository.ScheduleVisitParams{
			Project:  p.ID,
			Activity: f.Activity,
			Location: f.Location,
			Starts:   f.Starts,
			Ends:     f.Ends,
			Zone:     p.Zone,
			Visible:  f.Visible,
		})
		if err != nil {
			return 0, err
		}
		for _, employee := range f.Crew {
			if err = q.member(employee, p.Office); err != nil {
				return 0, err
			}
			if err = q.queries.ReserveCrew(q, repository.ReserveCrewParams{
				Employee: employee,
				ID:       f.ID,
			}); err != nil {
				return 0, err
			}
		}
		f.Status = "Planned"
	} else {
		f.ID, err = q.queries.UpdateVisit(q, repository.UpdateVisitParams{
			Status:  f.Status,
			ID:      f.ID,
			Project: p.ID,
		})
		if err == nil && f.Status != "Confirmed" {
			err = q.queries.ReleaseCrew(q, f.ID)
		}
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.record(p.ID, "Appointment "+f.Status, f)
}

func (s Server) scheduleRoutes(r chi.Router) {
	r.Get("/schedule", s.handle("operations", func(q request) (any, error) {
		return q.queries.ListSchedule(q, repository.ListScheduleParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/projects/{id}/schedule", s.handle("operations", save(visit)))
}

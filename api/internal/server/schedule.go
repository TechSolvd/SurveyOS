package server

import (
	"net/http"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) AddVisit(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "scheduling")
	if !ok {
		return
	}
	var v Visit
	if !read(w, r, &v) {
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
	job, ok := activeWork(ctx, q, e, v.Work, false)
	if !ok || len(v.Crew) == 0 {
		http.Error(w, "Check work and crew", http.StatusForbidden)
		return
	}
	start, end, ok := officeTimes(r, q, job.OfficeID, v.Starts, v.Ends)
	if !ok {
		http.Error(w, "Invalid office times", http.StatusBadRequest)
		return
	}
	ids := make([]int32, len(v.Crew))
	for i, id := range v.Crew {
		if !member(ctx, q, job.OfficeID, id) {
			http.Error(w, "Invalid crew member", http.StatusForbidden)
			return
		}
		ids[i] = int32(id)
	}
	// Lock in employee order across all offices. Check overlaps after acquiring the locks.
	locked, err := q.LockCrew(ctx, ids)
	if err != nil || len(locked) != len(ids) || !reserve(ctx, q, e.ID, "visit", v.Key) {
		http.Error(w, "Duplicate reservation", http.StatusConflict)
		return
	}
	id, err := q.AddVisit(ctx, database.AddVisitParams{
		WorkID:   job.Work.ID,
		Activity: v.Activity,
		Starts:   pgtype.Timestamptz{Time: start, Valid: true},
		Ends:     pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		http.Error(w, "Check visit details", http.StatusBadRequest)
		return
	}
	for _, person := range locked {
		n, err := q.ReserveCrew(ctx, database.ReserveCrewParams{ID: id, Employee: person})
		if err != nil || n != 1 {
			http.Error(w, "Crew scheduling conflict", http.StatusConflict)
			return
		}
	}
	if tx.Commit(ctx) != nil {
		http.Error(w, "Visit not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) UpdateVisit(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "scheduling")
	if !ok {
		return
	}
	var v Outcome
	if !read(w, r, &v) {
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
	job, ok := activeWork(ctx, q, e, v.Work, v.Status == "Cancelled")
	if !ok || v.Id <= 0 || v.Id > 2147483647 || v.Status == "Planned" {
		http.Error(w, "Invalid visit", http.StatusForbidden)
		return
	}
	n, err := q.UpdateVisit(ctx, database.UpdateVisitParams{WorkID: job.Work.ID, ID: int32(v.Id), Status: v.Status})
	if err != nil || n != 1 || tx.Commit(ctx) != nil {
		http.Error(w, "Visit not updated", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func officeTimes(r *http.Request, q *database.Queries, office int32, starts, ends string) (time.Time, time.Time, bool) {
	zone, err := q.OfficeZone(r.Context(), office)
	if err != nil {
		return time.Time{}, time.Time{}, false
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, time.Time{}, false
	}
	const layout = "2006-01-02T15:04"
	start, startErr := time.ParseInLocation(layout, starts, loc)
	end, endErr := time.ParseInLocation(layout, ends, loc)
	// Round-trip checks reject nonexistent local times at a daylight saving transition.
	valid := startErr == nil && endErr == nil && start.Format(layout) == starts && end.Format(layout) == ends && end.After(start)
	return start, end, valid
}

func (s server) Schedule(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "scheduling")
	if !ok {
		return
	}
	rows, err := s.queries.Schedule(r.Context(), database.ScheduleParams{Privileged: e.Privileged, Offices: e.Offices})
	if err != nil {
		http.Error(w, "Schedule unavailable", http.StatusInternalServerError)
		return
	}
	result := Schedule{Visits: []Appointment{}}
	for _, v := range rows {
		result.Visits = append(result.Visits, Appointment{
			Id: int(v.ID), Work: int(v.WorkID), Number: v.Number, Activity: v.Activity, Status: v.Status,
			Office: v.Office, Zone: v.Zone, Crew: v.Crew, Starts: v.Starts.Time.Format(time.RFC3339), Ends: v.Ends.Time.Format(time.RFC3339),
		})
	}
	respond(w, result)
}

func (s server) Availability(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "scheduling")
	if !ok {
		return
	}
	var input Window
	if !read(w, r, &input) {
		return
	}
	if !officeAccess(e, input.Office) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	start, end, ok := officeTimes(r, s.queries, int32(input.Office), input.Starts, input.Ends)
	if !ok {
		http.Error(w, "Invalid office times", http.StatusBadRequest)
		return
	}
	rows, err := s.queries.Availability(r.Context(), database.AvailabilityParams{
		Office: int32(input.Office),
		Starts: pgtype.Timestamptz{Time: start, Valid: true},
		Ends:   pgtype.Timestamptz{Time: end, Valid: true},
	})
	if err != nil {
		http.Error(w, "Schedule unavailable", http.StatusInternalServerError)
		return
	}
	result := Availability{Crew: []CrewOption{}}
	for _, c := range rows {
		result.Crew = append(result.Crew, CrewOption{Id: int(c.ID), Name: c.Name, Available: c.Available})
	}
	respond(w, result)
}

package main

import "github.com/go-chi/chi/v5"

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
	visitForm struct {
		ID                                       int
		Crew                                     []int
		Activity, Location, Starts, Ends, Status string
		Visible                                  bool
	}
	effortForm struct {
		Worked, Activity, Hours, Notes string
		Billable                       bool
		Replaces                       *int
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
	var ok bool
	err := q.row(`select exists(select from memberships m join employees e on e.id=m.employee where employee=$1 and office=$2 and active)`, employee, office).Scan(&ok)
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
		err = q.exec("delete from assignments where project=$1 and employee=$2 and responsibility=$3", p.ID, f.Employee, f.Responsibility)
	} else {
		if err = q.member(f.Employee, p.Office); err != nil {
			return 0, err
		}
		err = q.exec("insert into assignments values($1,$2,$3)", p.ID, f.Employee, f.Responsibility)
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
	if !p.active() && !(p.Held && f.ID != 0 && f.Status == "Cancelled") {
		return 0, invalid("Production paused or closed.")
	}
	if f.ID == 0 {
		if err = q.member(f.Employee, p.Office); err != nil {
			return 0, err
		}
		err = q.row("insert into tasks(project,employee,description,due) values($1,$2,$3,$4) returning id", p.ID, f.Employee, f.Description, f.Due).Scan(&f.ID)
		f.Status = "Open"
	} else {
		err = q.row("update tasks set status=$1 where id=$2 and project=$3 and status='Open' and $1 in ('Completed','Cancelled') returning id", f.Status, f.ID, p.ID).Scan(&f.ID)
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.record(p.ID, "Task "+f.Status, f)
}

func visit(q request, f visitForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() && !(p.Held && f.ID != 0 && f.Status == "Cancelled") {
		return 0, invalid("Production paused or closed.")
	}
	if f.ID == 0 {
		err = q.row(`insert into visits(project,activity,location,starts,ends,visible)
 values($1,$2,$3,$4::timestamp at time zone $6,$5::timestamp at time zone $6,$7) returning id`, p.ID, f.Activity, f.Location, f.Starts, f.Ends, p.Zone, f.Visible).Scan(&f.ID)
		if err != nil {
			return 0, err
		}
		for _, employee := range f.Crew {
			if err = q.member(employee, p.Office); err != nil {
				return 0, err
			}
			if err = q.exec("insert into crew(visit,employee,starts,ends) select id,$1,starts,ends from visits where id=$2", employee, f.ID); err != nil {
				return 0, err
			}
		}
		f.Status = "Planned"
	} else {
		err = q.row(`update visits set status=$1 where id=$2 and project=$3 and status in ('Planned','Confirmed') and $1 in ('Confirmed','Completed','Cancelled') returning id`, f.Status, f.ID, p.ID).Scan(&f.ID)
		if err == nil && f.Status != "Confirmed" {
			err = q.exec("update crew set reserved=false where visit=$1", f.ID)
		}
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.record(p.ID, "Appointment "+f.Status, f)
}

func effort(q request, f effortForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if f.Replaces != nil {
		var id int
		err = q.row("select id from current_effort where employee=$1 and project=$2 and id=$3", q.ID, p.ID, f.Replaces).Scan(&id)
		if err != nil {
			return 0, err
		}
	} else if !p.active() {
		return 0, conflict
	}
	// Keep the original entry. Only the final correction contributes to totals.
	var id int
	err = q.row(`insert into effort(project,employee,worked,activity,hours,billable,notes,replaces)
 values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, p.ID, q.ID, f.Worked, f.Activity, f.Hours, f.Billable, f.Notes, f.Replaces).Scan(&id)
	return id, err
}

func progress(q request, f progressForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() {
		return 0, conflict
	}
	err = q.row("update projects set deadline=$1,hours=$2,points=$3,collected=$4,revision=revision+1 where id=$5 and revision=$6 returning id", f.Deadline, f.Hours, f.Points, f.Collected, p.ID, f.Revision).Scan(&p.ID)
	if err != nil {
		return 0, err
	}
	return p.ID, q.record(p.ID, "Progress updated", f)
}

func (s server) workRoutes(r chi.Router) {
	r.Get("/directory", s.handle("operations", func(q request) (any, error) {
		return q.list(`select e.id,e.name,e.initials,m.office from employees e join memberships m on m.employee=e.id where e.active and ($1 or office=any($2)) order by e.name`, q.Admin, q.Offices)
	}))
	r.Get("/tasks", s.handle("operations", func(q request) (any, error) {
		return q.list(`select t.*,e.name,t.due<(now() at time zone o.zone)::date overdue from tasks t join employees e on e.id=t.employee
 join projects p on p.id=t.project join clients c on c.id=p.client join offices o on o.id=c.office
 where $1 or c.office=any($2) order by due`, q.Admin, q.Offices)
	}))
	r.Get("/assignments", s.handle("operations", func(q request) (any, error) {
		return q.list(`select a.*,e.name from assignments a join employees e on e.id=a.employee
 join projects p on p.id=a.project join clients c on c.id=p.client where $1 or c.office=any($2)`, q.Admin, q.Offices)
	}))
	r.Get("/schedule", s.handle("operations", func(q request) (any, error) {
		return q.list(`select v.*,o.zone,v.starts at time zone o.zone local_start,v.ends at time zone o.zone local_end,
 array(select e.name from crew k join employees e on e.id=k.employee where visit=v.id) crew
 from visits v join projects p on p.id=v.project join clients c on c.id=p.client join offices o on o.id=c.office
 where $1 or c.office=any($2) order by starts`, q.Admin, q.Offices)
	}))
	r.Get("/time", s.handle("operations", func(q request) (any, error) {
		return q.list(`select t.*,e.name from current_effort t join employees e on e.id=t.employee join projects p on p.id=t.project
 join clients c on c.id=p.client where ($1 or c.office=any($2)) and ($3 or employee=$4) order by worked desc`, q.Admin, q.Offices, q.can("project_time"), q.ID)
	}))
	r.Post("/projects/{id}/assignments", s.handle("operations", save(assign)))
	r.Post("/projects/{id}/tasks", s.handle("operations", save(task)))
	r.Post("/projects/{id}/schedule", s.handle("operations", save(visit)))
	r.Post("/projects/{id}/time", s.handle("operations", save(effort)))
	r.Post("/projects/{id}/progress", s.handle("operations", save(progress)))
	r.Post("/projects/{id}/updates", s.handle("operations", save(func(q request, f updateForm) (int, error) {
		p, err := q.project()
		if err != nil {
			return 0, err
		}
		if err = q.exec("insert into updates(project,status,body,visible) values($1,$2,$3,$4)", p.ID, f.Status, f.Body, f.Visible); err != nil {
			return 0, err
		}
		return p.ID, q.record(p.ID, "Customer update", f)
	})))
}

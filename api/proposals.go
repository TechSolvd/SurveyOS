package main

import "github.com/go-chi/chi/v5"

type project struct {
	ID, Office, Client, Revision int
	Stage, Zone                  string
	Held, Archived               bool
}

func (q request) project() (project, error) {
	var p project
	err := q.row(`select p.id,c.office,p.client,p.revision,p.stage,o.zone,p.held,p.archived from projects p
 join clients c on c.id=p.client join offices o on o.id=c.office where p.id=$1 for update of p`, q.pathID()).Scan(&p.ID, &p.Office, &p.Client, &p.Revision, &p.Stage, &p.Zone, &p.Held, &p.Archived)
	if err == nil && !q.officeAllowed(p.Office) {
		return p, forbidden
	}
	return p, err
}

func (p project) active() bool {
	return !p.Archived && !p.Held && p.Stage != "Completed" && p.Stage != "Cancelled" && p.Stage != "Proposed" && p.Stage != "Rejected"
}

type termsForm struct {
	ID, Revision                                                  int
	Scope, Exclusions, Assumptions, Fee, Deposit, Timeline, Notes string
}

func terms(q request, f termsForm) (int, error) {
	if !usd.MatchString(f.Fee) {
		return 0, invalid("Enter a USD fee.")
	}
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() && p.Stage != "Proposed" {
		return 0, conflict
	}
	if f.ID == 0 {
		if !p.active() {
			return 0, conflict
		}
		err = q.row(`insert into proposals(project,number,change_order) values($1,'P-'||next_number((now() at time zone $2)::date),true) returning id,revision`, p.ID, p.Zone).Scan(&f.ID, &f.Revision)
		if err != nil {
			return 0, err
		}
	}
	err = q.row(`update proposals set revision=revision+1,status='Draft' where id=$1 and project=$2 and revision=$3 and status in ('Draft','Sent') returning revision`, f.ID, p.ID, f.Revision).Scan(&f.Revision)
	if err != nil {
		return 0, err
	}
	if err = q.exec(`insert into terms(proposal,revision,scope,exclusions,assumptions,fee,deposit,timeline,notes,actor)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, f.ID, f.Revision, f.Scope, f.Exclusions, f.Assumptions, f.Fee, f.Deposit, f.Timeline, f.Notes, q.ID); err != nil {
		return 0, err
	}
	return f.ID, q.record(p.ID, "Proposal revised", f.ID)
}

type decisionForm struct {
	ID, Revision                     int
	Status, Maker, Decided, Evidence string
}

func decision(q request, f decisionForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if !p.active() && p.Stage != "Proposed" {
		return 0, conflict
	}
	var change bool
	err = q.row(`update proposals set status=$1,revision=revision+1 where id=$2 and project=$3 and revision=$4
 and status in ('Draft','Sent') and $1 in ('Sent','Accepted','Rejected')
 and exists(select from terms where proposal=$2) returning change_order`, f.Status, f.ID, p.ID, f.Revision).Scan(&change)
	if err != nil {
		return 0, err
	}
	if f.Status != "Sent" {
		if err = q.exec("insert into decisions values($1,$2,$3,$4,$5)", f.ID, f.Maker, f.Decided, f.Evidence, q.ID); err != nil {
			return 0, err
		}
		// A change order modifies scope only. Acceptance never allocates another job.
		if !change {
			err = q.exec(`update projects set stage=case when $2 then 'Research' else 'Rejected' end,
 started=case when $2 then now() end,entered=now(),revision=revision+1 where id=$1`, p.ID, f.Status == "Accepted")
			if err != nil {
				return 0, err
			}
		}
	}
	return f.ID, q.record(p.ID, "Proposal "+f.Status, f)
}

func (s server) proposalRoutes(r chi.Router) {
	r.Get("/projects/{id}/proposals", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.list(`select a.*,d.maker,d.decided,d.evidence,
 (select json_agg(t order by revision desc) from (select *,fee::text amount from terms where proposal=a.id)t) versions
 from proposals a left join decisions d on d.proposal=a.id where project=$1 order by id`, p.ID)
	}))
	r.Post("/projects/{id}/terms", s.handle("operations", save(terms)))
	r.Post("/projects/{id}/decision", s.handle("operations", save(decision)))
	r.Get("/projects/{id}/history", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.list("select h.*,e.name from history h join employees e on e.id=h.actor where project=$1 order by h.id desc", p.ID)
	}))
}

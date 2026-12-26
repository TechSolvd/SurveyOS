package main

import "slices"

type transitionForm struct {
	Revision int
	Stage    string
}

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
		err = q.exec("update projects set archived=false,revision=revision+1 where id=$1", p.ID)
	case f.Stage == "Archive" && !p.Archived && (p.Stage == "Completed" || p.Stage == "Cancelled"):
		var unresolved bool
		if err = q.row("select exists(select from balances where project=$1 and (issued is null or outstanding<>0))", p.ID).Scan(&unresolved); err != nil {
			return 0, err
		}
		if unresolved {
			return 0, invalid("Resolve draft invoices and balances before archiving.")
		}
		err = q.exec("update projects set archived=true,revision=revision+1 where id=$1", p.ID)
	case f.Stage == "Hold" && p.active(), f.Stage == "Resume" && p.Held:
		err = q.exec("update projects set held=not held,revision=revision+1 where id=$1", p.ID)
	case p.active() || p.Held && f.Stage == "Cancelled":
		closing := f.Stage == "Completed" || f.Stage == "Cancelled"
		if closing {
			var outstanding bool
			err = q.row(`select exists(select from tasks where project=$1 and status='Open') or
 exists(select from visits where project=$1 and status in ('Planned','Confirmed'))`, p.ID).Scan(&outstanding)
			if err != nil {
				return 0, err
			}
			if outstanding {
				return 0, invalid("Complete or cancel open tasks and appointments first.")
			}
		} else if !slices.Contains([]string{"Research", "Fieldwork", "Drafting", "Review", "Rework", "Delivery"}, f.Stage) {
			return 0, conflict
		}
		err = q.exec("update projects set stage=$1,held=false,entered=now(),closed=case when $2 then now() end,revision=revision+1 where id=$3", f.Stage, closing, p.ID)
	default:
		return 0, conflict
	}
	if err != nil {
		return 0, err
	}
	return p.ID, q.record(p.ID, f.Stage, f)
}

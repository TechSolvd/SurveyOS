package main

import (
	"regexp"

	"github.com/go-chi/chi/v5"
)

var usd = regexp.MustCompile(`^[0-9]{1,12}(\.[0-9]{1,2})?$`)

type (
	invoiceForm struct {
		ID, Revision, Project      int
		Number, Amount, Due, Notes string
		Issued                     *string
	}
	paymentForm struct {
		Invoice                 int
		Amount, Paid, Reference string
	}
	reversalForm struct {
		Payment int
		Reason  string
	}
)

func invoice(q request, f invoiceForm) (int, error) {
	if !usd.MatchString(f.Amount) {
		return 0, invalid("Enter dollars with up to two decimal places.")
	}
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if p.Archived || p.Stage == "Proposed" || p.Stage == "Rejected" {
		return 0, conflict
	}
	f.Project = p.ID
	if f.ID == 0 {
		err = q.row(`insert into invoices(project,number,amount,due,notes,issued) values($1,$2,$3,$4,$5,$6) returning id`, p.ID, f.Number, f.Amount, f.Due, f.Notes, f.Issued).Scan(&f.ID)
	} else {
		err = q.row(`update invoices set number=$1,amount=$2,due=$3,notes=$4,issued=$5,revision=revision+1
 where id=$6 and project=$7 and issued is null and revision=$8 returning id`, f.Number, f.Amount, f.Due, f.Notes, f.Issued, f.ID, p.ID, f.Revision).Scan(&f.ID)
	}
	if err != nil {
		return 0, err
	}
	return f.ID, q.audit("Invoice saved", f)
}

func payment(q request, f paymentForm) (int, error) {
	if !usd.MatchString(f.Amount) {
		return 0, invalid("Enter dollars with up to two decimal places.")
	}
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if p.Archived {
		return 0, conflict
	}
	// The project row lock also serializes payments with archival.
	var id int
	err = q.row(`insert into payments(invoice,amount,paid,reference,actor)
 select id,$1,$2,$3,$4 from balances where id=$5 and project=$6 and issued is not null and outstanding>=$1 returning id`,
		f.Amount, f.Paid, f.Reference, q.ID, f.Invoice, p.ID).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.audit("Payment recorded", id)
}

func reversal(q request, f reversalForm) (int, error) {
	p, err := q.project()
	if err != nil {
		return 0, err
	}
	if p.Archived {
		return 0, conflict
	}
	var id int
	err = q.row(`insert into reversals(payment,reason,actor)
 select p.id,$1,$2 from payments p join invoices i on i.id=p.invoice where p.id=$3 and i.project=$4 returning payment`, f.Reason, q.ID, f.Payment, p.ID).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.audit("Payment reversed", id)
}

func (s server) billingRoutes(r chi.Router) {
	r.Get("/billing", s.handle("", func(q request) (any, error) {
		if !q.can("accounting") && !q.can("invoicing") && !q.can("payments") {
			return nil, forbidden
		}
		return q.list(`select p.id,p.number,s.name,c.name customer,
 (select json_agg(i order by i.due) from (
 select b.id,b.number,b.amount::text,b.notes,b.revision,b.issued,b.due,b.received::text,b.outstanding::text,
 b.issued is not null and b.outstanding>0 and b.due<(now() at time zone o.zone)::date overdue,
 (select json_agg(json_build_object('id',a.id,'paid',a.paid,'amount',a.amount::text,'reference',a.reference,'reason',r.reason))
 from payments a left join reversals r on r.payment=a.id where a.invoice=b.id) payments
 from balances b where b.project=p.id)i) invoices
 from projects p join clients c on c.id=p.client join sites s on s.id=p.site join offices o on o.id=c.office
 where p.started is not null and ($1 or c.office=any($2)) order by p.id desc`, q.Admin, q.Offices)
	}))
	r.Post("/projects/{id}/invoices", s.handle("invoicing", save(invoice)))
	r.Post("/projects/{id}/payments", s.handle("payments", save(payment)))
	r.Post("/projects/{id}/reversals", s.handle("payments", save(reversal)))
	r.Get("/performance", s.handle("performance", func(q request) (any, error) {
		return q.list(`with work as(select p.* from projects p join clients c on c.id=p.client where $1 or c.office=any($2)),
 quotes as(select a.status,t.fee from proposals a join work w on w.id=a.project
 join lateral(select fee from terms where proposal=a.id order by revision desc limit 1)t on true),
 sales as(select b.* from balances b join work w on w.id=b.project where b.issued is not null)
 select (select count(*) from work where started is not null and closed is null) active,
 (select coalesce(sum(collected),0) from work) points,
 (select coalesce(sum(fee),0)::text from quotes where status in ('Draft','Sent')) pipeline,
 (select coalesce(sum(fee),0)::text from quotes where status='Accepted') accepted,
 coalesce(sum(amount),0)::text invoiced,coalesce(sum(received),0)::text received,coalesce(sum(outstanding),0)::text outstanding,
 (select coalesce(sum(hours),0) from current_effort where project in(select id from work)) effort from sales`, q.Admin, q.Offices)
	}))
}

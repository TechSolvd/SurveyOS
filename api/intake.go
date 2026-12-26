package main

import (
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type (
	clientForm struct {
		ID, Office, Revision              int
		Kind, Name, Email, Phone, Billing string
	}
	contactForm struct {
		Client                                                     int
		Name, Email, Phone                                         string
		Primary, Manager, Accounting, CompanyAccess, BillingAccess bool
	}
	siteForm struct {
		ID, Client, Revision                                                                                       int
		Name, Service, Owner, Address, City, County, State, Zip, Township, Parcel, TaxMap, Subdivision, Lot, Notes string
	}
	intakeForm struct {
		Site          int
		Kind, Source  string
		Fee, Reminder *string
	}
	followupForm struct {
		ID, Revision  int
		Status, Notes string
		Reminder      *string
	}
)

func (q request) officeAllowed(id int) bool { return q.Admin || slices.Contains(q.Offices, id) }
func (q request) clientOffice(client int) (int, error) {
	var office int
	err := q.row("select office from clients where id=$1", client).Scan(&office)
	if err != nil {
		return 0, err
	}
	if !q.officeAllowed(office) {
		return 0, forbidden
	}
	return office, nil
}

func client(q request, f clientForm) (int, error) {
	if !q.officeAllowed(f.Office) {
		return 0, forbidden
	}
	var id int
	if f.ID == 0 {
		err := q.row("insert into clients(office,kind,name,email,phone,billing) values($1,$2,$3,$4,$5,$6) returning id", f.Office, f.Kind, f.Name, f.Email, f.Phone, f.Billing).Scan(&id)
		return id, err
	}
	err := q.row("update clients set kind=$1,name=$2,email=$3,phone=$4,billing=$5,revision=revision+1 where id=$6 and revision=$7 and office=$8 returning id", f.Kind, f.Name, f.Email, f.Phone, f.Billing, f.ID, f.Revision, f.Office).Scan(&id)
	return id, err
}

func contact(q request, f contactForm) (int, error) {
	if _, err := q.clientOffice(f.Client); err != nil {
		return 0, err
	}
	if f.Primary {
		if err := q.exec("update contacts set primary_contact=false where client=$1", f.Client); err != nil {
			return 0, err
		}
	}
	var id int
	err := q.row(`insert into contacts(client,name,email,phone,primary_contact,manager,accounting,company_access,billing_access)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`, f.Client, f.Name, f.Email, f.Phone, f.Primary, f.Manager, f.Accounting, f.CompanyAccess, f.BillingAccess).Scan(&id)
	return id, err
}

func site(q request, f siteForm) (int, error) {
	if _, err := q.clientOffice(f.Client); err != nil {
		return 0, err
	}
	args := []any{f.Client, f.Name, f.Service, f.Owner, f.Address, f.City, f.County, f.State, f.Zip, f.Township, f.Parcel, f.TaxMap, f.Subdivision, f.Lot, f.Notes}
	sql := `insert into sites(client,name,service,owner,address,city,county,state,zip,township,parcel,tax_map,subdivision,lot,notes)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) returning id`
	if f.ID != 0 {
		sql = `update sites set name=$2,service=$3,owner=$4,address=$5,city=$6,county=$7,state=$8,zip=$9,township=$10,
 parcel=$11,tax_map=$12,subdivision=$13,lot=$14,notes=$15,revision=revision+1 where client=$1 and id=$16 and revision=$17 returning id`
		args = append(args, f.ID, f.Revision)
	}
	var id int
	err := q.row(sql, args...).Scan(&id)
	return id, err
}

func followup(q request, f followupForm) (int, error) {
	var id int
	err := q.row(`update leads l set status=$1,reminder=$2,revision=l.revision+1 from sites s join clients c on c.id=s.client
 where l.site=s.id and l.id=$3 and l.revision=$4 and l.status<>'Converted' and $1<>'Converted'
 and ($5 or c.office=any($6)) returning l.id`, f.Status, f.Reminder, f.ID, f.Revision, q.Admin, q.Offices).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.exec("insert into followups(lead,actor,notes,status) values($1,$2,$3,$4)", id, q.ID, f.Notes, f.Status)
}

func (q request) record(project int, action string, details any) error {
	return q.exec("insert into history(project,actor,action,details) values($1,$2,$3,$4)", project, q.ID, action, details)
}

func intake(q request, f intakeForm) (int, error) {
	var client, id int
	if err := q.row("select client from sites where id=$1 for update", f.Site).Scan(&client); err != nil {
		return 0, err
	}
	office, err := q.clientOffice(client)
	if err != nil {
		return 0, err
	}
	if f.Kind == "Inquiry" {
		err = q.row("insert into leads(site,source,fee,reminder) values($1,$2,$3,$4) returning id", f.Site, f.Source, f.Fee, f.Reminder).Scan(&id)
		return id, err
	}
	if f.Kind != "Proposal" && f.Kind != "Direct" {
		return 0, invalid("Choose proposal or direct work.")
	}
	var eligible bool
	err = q.row("select not exists(select from leads where site=$1 and status not in ('Qualified','Converted'))", f.Site).Scan(&eligible)
	if err != nil {
		return 0, err
	}
	if !eligible {
		return 0, invalid("Qualify the inquiry before conversion.")
	}
	if err = q.exec("update leads set status='Converted',revision=revision+1,reminder=null where site=$1 and status='Qualified'", f.Site); err != nil {
		return 0, err
	}
	// Reserve one number for the lifetime of this work, even if it is rejected.
	err = q.row(`insert into projects(site,client,number,stage,started)
 select $1,$2,next_number((now() at time zone zone)::date),
 case when $3 then 'Proposed' else 'Research' end,case when not $3 then now() end from offices where id=$4 returning id`, f.Site, client, f.Kind == "Proposal", office).Scan(&id)
	if err != nil {
		return 0, err
	}
	if f.Kind == "Proposal" {
		if err = q.exec("insert into proposals(project,number,change_order) select id,'P-'||number,false from projects where id=$1", id); err != nil {
			return 0, err
		}
	}
	return id, q.record(id, f.Kind, f)
}

func (q request) pathID() int { id, _ := strconv.Atoi(chi.URLParam(q.r, "id")); return id }
func (s server) intakeRoutes(r chi.Router) {
	r.Get("/clients", s.handle("operations", func(q request) (any, error) {
		return q.list("select * from clients where $1 or office=any($2) order by name", q.Admin, q.Offices)
	}))
	r.Post("/clients", s.handle("operations", save(client)))
	r.Get("/contacts", s.handle("operations", func(q request) (any, error) {
		return q.list("select t.* from contacts t join clients c on t.client=c.id where $1 or office=any($2)", q.Admin, q.Offices)
	}))
	r.Post("/contacts", s.handle("operations", save(contact)))
	r.Get("/sites", s.handle("operations", func(q request) (any, error) {
		return q.list(`select s.*,l.id lead,l.status,l.reminder,l.source,l.fee::text,l.revision lead_revision,
 (select json_agg(f order by at desc) from followups f where lead=l.id) followups
 from sites s join clients c on s.client=c.id left join leads l on l.site=s.id where $1 or office=any($2) order by s.id desc`, q.Admin, q.Offices)
	}))
	r.Post("/sites", s.handle("operations", save(site)))
	r.Post("/intake", s.handle("operations", save(intake)))
	r.Post("/followups", s.handle("operations", save(followup)))
	r.Get("/projects", s.handle("operations", func(q request) (any, error) {
		return q.list(`select p.*,case when stage in ('Proposed','Rejected') then 'P-' else '' end||p.number display,
 s.name,s.address,s.parcel,s.service,c.name customer,c.office,o.zone,v.viewed,
 current_date-created::date age,current_date-entered::date stage_days
 from projects p join sites s on s.id=p.site join clients c on c.id=p.client join offices o on o.id=c.office
 left join recent v on v.project=p.id and v.employee=$3
 where $1 or c.office=any($2) order by p.id desc`, q.Admin, q.Offices, q.ID)
	}))
	r.Post("/projects/{id}/view", s.handle("operations", func(q request) (any, error) {
		return nil, q.exec(`insert into recent(employee,project) select $1,p.id from projects p join clients c on c.id=p.client
 where p.id=$2 and ($3 or c.office=any($4)) on conflict(employee,project) do update set viewed=now()`, q.ID, q.pathID(), q.Admin, q.Offices)
	}))
}

package main

import "github.com/go-chi/chi/v5"

type (
	parcelForm struct {
		Kind, Identifier, Owner, Subdivision, Lot string
		Parent, Adjoins                           *int
	}
	sourceForm struct {
		Kind, Name, Jurisdiction, Book, Page, Instrument string
		Recorded                                         *string
	}
	findingForm struct {
		Parcel                       int
		Kind, Grantor, Grantee, Body string
		Done                         bool
		Deed                         *int
		Sources                      []int
	}
	productionForm struct {
		Kind, Label, Notes, System, Horizontal, Vertical, Units, Geoid, Bearing, Plan, Homeowner, Deliverable string
		Northing, Easting, Elevation, Scale, Area, Ordered, Completed                                         *string
		Parcel, Source, Corrects                                                                              *int
	}
)

func (q request) productionProject() (project, error) {
	p, err := q.project()
	if err == nil && !p.active() {
		err = invalid("Resume active work before adding production records.")
	}
	return p, err
}

func parcel(q request, f parcelForm) (int, error) {
	p, err := q.productionProject()
	if err != nil {
		return 0, err
	}
	var id int
	err = q.row(`insert into parcels(project,kind,identifier,owner,subdivision,lot,parent,adjoins)
 values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, p.ID, f.Kind, f.Identifier, f.Owner, f.Subdivision, f.Lot, f.Parent, f.Adjoins).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.record(p.ID, "Parcel added", id)
}

func source(q request, f sourceForm) (int, error) {
	p, err := q.productionProject()
	if err != nil {
		return 0, err
	}
	var id int
	err = q.row(`insert into sources(project,kind,name,recorded,jurisdiction,book,page,instrument)
 values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, p.ID, f.Kind, f.Name, f.Recorded, f.Jurisdiction, f.Book, f.Page, f.Instrument).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.record(p.ID, "Source added", id)
}

func finding(q request, f findingForm) (int, error) {
	p, err := q.productionProject()
	if err != nil {
		return 0, err
	}
	var id int
	err = q.row(`insert into findings(project,parcel,kind,grantor,grantee,body,done,deed,actor)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`, p.ID, f.Parcel, f.Kind, f.Grantor, f.Grantee, f.Body, f.Done, f.Deed, q.ID).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err = q.exec("insert into citations select $1,unnest($2::int[]),$3", id, f.Sources, p.ID); err != nil {
		return 0, err
	}
	return id, q.record(p.ID, "Research recorded", id)
}

func production(q request, f productionForm) (int, error) {
	p, err := q.productionProject()
	if err != nil {
		return 0, err
	}
	var id int
	err = q.row(`insert into production(project,kind,label,notes,parcel,source,northing,easting,elevation,system,horizontal,vertical,units,geoid,scale,bearing,
 area,plan,homeowner,deliverable,ordered,completed,actor,corrects)
 values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24) returning id`,
		p.ID, f.Kind, f.Label, f.Notes, f.Parcel, f.Source, f.Northing, f.Easting, f.Elevation, f.System, f.Horizontal, f.Vertical, f.Units, f.Geoid, f.Scale, f.Bearing,
		f.Area, f.Plan, f.Homeowner, f.Deliverable, f.Ordered, f.Completed, q.ID, f.Corrects).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, q.record(p.ID, "Production recorded", id)
}

func (s server) researchRoutes(r chi.Router) {
	r.Post("/projects/{id}/parcels", s.handle("operations", save(parcel)))
	r.Post("/projects/{id}/sources", s.handle("operations", save(source)))
	r.Post("/projects/{id}/findings", s.handle("operations", save(finding)))
	r.Post("/projects/{id}/production", s.handle("operations", save(production)))
	r.Get("/projects/{id}/research", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.list(`select
 (select json_agg(a) from parcels a where project=$1) parcels,
 (select json_agg(s) from sources s where project=$1) sources,
 (select json_agg(v) from (select f.*,array(select source from citations where finding=f.id) sources from findings f where project=$1)v) findings,
 (select json_agg(v) from (select a.*,b.id replaced from production a left join production b on b.corrects=a.id where a.project=$1)v) production,
 (select json_agg(v) from (select units,sum(area)::text total from production a where a.project=$1 and kind='Impervious surface'
 and not exists(select from production where corrects=a.id) group by units)v) areas`, p.ID)
	}))
}

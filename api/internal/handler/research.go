package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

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
	id, err = q.queries.CreateParcel(q, repository.CreateParcelParams{
		Project:     p.ID,
		Kind:        f.Kind,
		Identifier:  f.Identifier,
		Owner:       f.Owner,
		Subdivision: f.Subdivision,
		Lot:         f.Lot,
		Parent:      f.Parent,
		Adjoins:     f.Adjoins,
	})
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
	id, err = q.queries.CreateSource(q, repository.CreateSourceParams{
		Project:      p.ID,
		Kind:         f.Kind,
		Name:         f.Name,
		Recorded:     f.Recorded,
		Jurisdiction: f.Jurisdiction,
		Book:         f.Book,
		Page:         f.Page,
		Instrument:   f.Instrument,
	})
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
	id, err = q.queries.CreateFinding(q, repository.CreateFindingParams{
		Project: p.ID,
		Parcel:  f.Parcel,
		Kind:    f.Kind,
		Grantor: f.Grantor,
		Grantee: f.Grantee,
		Body:    f.Body,
		Done:    f.Done,
		Deed:    f.Deed,
		Actor:   q.ID,
	})
	if err != nil {
		return 0, err
	}
	if err = q.queries.CiteSources(q, repository.CiteSourcesParams{
		ID:      id,
		Sources: f.Sources,
		Project: p.ID,
	}); err != nil {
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
	id, err = q.queries.CreateProduction(q, repository.CreateProductionParams{
		Project:     p.ID,
		Kind:        f.Kind,
		Label:       f.Label,
		Notes:       f.Notes,
		Parcel:      f.Parcel,
		Source:      f.Source,
		Northing:    f.Northing,
		Easting:     f.Easting,
		Elevation:   f.Elevation,
		System:      f.System,
		Horizontal:  f.Horizontal,
		Vertical:    f.Vertical,
		Units:       f.Units,
		Geoid:       f.Geoid,
		Scale:       f.Scale,
		Bearing:     f.Bearing,
		Area:        f.Area,
		Plan:        f.Plan,
		Homeowner:   f.Homeowner,
		Deliverable: f.Deliverable,
		Ordered:     f.Ordered,
		Completed:   f.Completed,
		Actor:       q.ID,
		Corrects:    f.Corrects,
	})
	if err != nil {
		return 0, err
	}
	return id, q.record(p.ID, "Production recorded", id)
}

func (s Server) researchRoutes(r chi.Router) {
	r.Post("/projects/{id}/parcels", s.handle("operations", save(parcel)))
	r.Post("/projects/{id}/sources", s.handle("operations", save(source)))
	r.Post("/projects/{id}/findings", s.handle("operations", save(finding)))
	r.Post("/projects/{id}/production", s.handle("operations", save(production)))
	r.Get("/projects/{id}/research", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.queries.GetResearch(q, p.ID)
	}))
}

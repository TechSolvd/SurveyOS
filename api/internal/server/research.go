package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) Research(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "research")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	row, err := s.queries.GetWork(ctx, int32(input.Id))
	if err != nil || int(row.Work.ID) != input.Id || row.Work.Stage == "Proposal" || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	result := Research{Parcels: []Parcel{}, Sources: []Source{}, Findings: []Finding{}}
	parcels, err := s.queries.Parcels(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "Cannot load parcels", http.StatusInternalServerError)
		return
	}
	for _, p := range parcels {
		result.Parcels = append(result.Parcels, Parcel{
			Id:           int(p.ID),
			Work:         input.Id,
			Parent:       int(p.ParentID.Int32),
			Relationship: p.Relationship,
			Identifier:   p.Identifier,
			Owner:        p.Owner,
			Subdivision:  p.Subdivision,
			Lot:          p.Lot,
		})
	}
	sources, err := s.queries.Sources(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "Cannot load sources", http.StatusInternalServerError)
		return
	}
	for _, p := range sources {
		result.Sources = append(result.Sources, Source{
			Id:           int(p.ID),
			Work:         input.Id,
			Kind:         p.Kind,
			Reference:    p.Reference,
			Jurisdiction: p.Jurisdiction,
			Recorded:     dayString(p.Recorded),
			Book:         p.Book,
			Page:         p.Page,
			Instrument:   p.Instrument,
		})
	}
	findings, err := s.queries.Findings(ctx, row.Work.ID)
	if err != nil {
		http.Error(w, "Cannot load research", http.StatusInternalServerError)
		return
	}
	for _, f := range findings {
		result.Findings = append(result.Findings, Finding{
			Id:      int(f.ID),
			Work:    input.Id,
			Kind:    f.Kind,
			Parcel:  int(f.ParcelID),
			Source:  int(f.SourceID.Int32),
			Grantor: f.Grantor,
			Grantee: f.Grantee,
			Note:    f.Note,
			Checked: f.Checked,
			Created: f.Created.Time.Format(time.RFC3339),
		})
	}
	respond(w, result)
}

func (s server) AddParcel(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "research")
	if !ok {
		return
	}
	var p Parcel
	if !read(w, r, &p) {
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
	job, ok := activeWork(ctx, q, e, p.Work, false)
	if !ok || p.Parent < 0 || p.Parent > 2147483647 {
		http.Error(w, "Check parcel", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "parcel", p.Key) {
		http.Error(w, "Duplicate parcel", http.StatusConflict)
		return
	}
	err = q.AddParcel(ctx, database.AddParcelParams{
		WorkID:       job.Work.ID,
		Relationship: p.Relationship,
		Identifier:   p.Identifier,
		ParentID:     pgtype.Int4{Int32: int32(p.Parent), Valid: p.Parent != 0},
		Owner:        p.Owner,
		Subdivision:  p.Subdivision,
		Lot:          p.Lot,
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check parcel and parent", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) AddSource(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "research")
	if !ok {
		return
	}
	var p Source
	if !read(w, r, &p) {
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
	job, ok := activeWork(ctx, q, e, p.Work, false)
	if !ok {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "source", p.Key) || p.Recorded != "" && !dateValue(p.Recorded).Valid {
		http.Error(w, "Check source", http.StatusConflict)
		return
	}
	err = q.AddSource(ctx, database.AddSourceParams{
		WorkID:       job.Work.ID,
		Kind:         p.Kind,
		Reference:    p.Reference,
		Jurisdiction: p.Jurisdiction,
		Recorded:     dateValue(p.Recorded),
		Book:         p.Book,
		Page:         p.Page,
		Instrument:   p.Instrument,
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Source not saved", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) AddFinding(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "research")
	if !ok {
		return
	}
	var f Finding
	if !read(w, r, &f) {
		return
	}
	if f.Parcel <= 0 || f.Parcel > 2147483647 || f.Source < 0 || f.Source > 2147483647 || f.Kind == "Transfer" && (strings.TrimSpace(f.Grantor) == "" || strings.TrimSpace(f.Grantee) == "") {
		http.Error(w, "Check parties and parcel", http.StatusBadRequest)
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
	job, ok := activeWork(ctx, q, e, f.Work, false)
	if !ok {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "finding", f.Key) {
		http.Error(w, "Duplicate research", http.StatusConflict)
		return
	}
	n, err := q.AddFinding(ctx, database.AddFindingParams{
		WorkID:   job.Work.ID,
		ParcelID: int32(f.Parcel),
		SourceID: pgtype.Int4{Int32: int32(f.Source), Valid: f.Source != 0},
		Kind:     f.Kind,
		Grantor:  f.Grantor,
		Grantee:  f.Grantee,
		Note:     f.Note,
		Checked:  f.Checked,
		Author:   e.ID,
	})
	if err != nil || n != 1 || tx.Commit(ctx) != nil {
		http.Error(w, "Check source and parcel. Transfers require a deed.", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) CheckFinding(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "research")
	if !ok {
		return
	}
	var input Checklist
	if !read(w, r, &input) {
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
	job, ok := activeWork(ctx, q, e, input.Work, false)
	if !ok {
		http.Error(w, "Check office and project stage", http.StatusForbidden)
		return
	}
	if input.Id < 1 || input.Id > 2147483647 {
		http.Error(w, "Invalid item", http.StatusBadRequest)
		return
	}
	n, err := q.CheckFinding(ctx, database.CheckFindingParams{ID: int32(input.Id), WorkID: job.Work.ID, Checked: input.Checked})
	if n != 1 {
		http.Error(w, "Reload the checklist", http.StatusConflict)
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

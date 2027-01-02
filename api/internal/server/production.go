package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s server) Production(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	ctx := r.Context()
	q := s.queries
	row, err := q.GetWork(ctx, int32(input.Id))
	id := row.Work.ID
	if err != nil || int(id) != input.Id || row.Work.Stage == "Proposal" || !officeAccess(e, int(row.OfficeID)) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	result := Survey{Control: []Control{}, Items: []PlatItem{}, Lots: []Lot{}, Deliverables: []Deliverable{}}
	settings, err := q.Settings(ctx, id)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "Settings unavailable", http.StatusInternalServerError)
		return
	}
	result.Settings = SurveySettings{
		Work:             input.Id,
		Version:          int(settings.Version),
		TitleBlock:       settings.TitleBlock,
		CoordinateSystem: settings.CoordinateSystem,
		HorizontalDatum:  settings.HorizontalDatum,
		VerticalDatum:    settings.VerticalDatum,
		Units:            settings.Units,
		Geoid:            settings.Geoid,
		ScaleFactor:      settings.ScaleFactor,
		BearingBasis:     settings.BearingBasis,
	}
	points, err := q.ControlPoints(ctx, id)
	if err != nil {
		http.Error(w, "Control unavailable", http.StatusInternalServerError)
		return
	}
	for _, p := range points {
		result.Control = append(result.Control, Control{
			Version:   int(p.Version),
			Work:      input.Id,
			Id:        int(p.ID),
			Label:     p.Label,
			Benchmark: p.Benchmark,
			Ngs:       p.Ngs,
			Northing:  p.Northing,
			Easting:   p.Easting,
			Elevation: p.Elevation,
			Notes:     p.Notes,
		})
	}
	items, err := q.PlatItems(ctx, id)
	if err != nil {
		http.Error(w, "Plat unavailable", http.StatusInternalServerError)
		return
	}
	for _, p := range items {
		result.Items = append(result.Items, PlatItem{
			Work:    input.Id,
			Id:      int(p.ID),
			Kind:    p.Kind,
			Label:   p.Label,
			Details: p.Details,
			Area:    p.AreaText,
			Source:  int(p.SourceID.Int32),
			Version: int(p.Version),
		})
	}
	result.TotalArea, err = q.TotalArea(ctx, id)
	if err != nil {
		http.Error(w, "Area unavailable", http.StatusInternalServerError)
		return
	}
	lots, err := q.Lots(ctx, id)
	if err != nil {
		http.Error(w, "Lots unavailable", http.StatusInternalServerError)
		return
	}
	for _, l := range lots {
		result.Lots = append(result.Lots, Lot{
			Version:   int(l.Version),
			Work:      input.Id,
			Id:        int(l.ID),
			Number:    l.Number,
			HousePlan: l.HousePlan,
			Homeowner: l.Homeowner,
		})
	}
	deliverables, err := q.Deliverables(ctx, id)
	if err != nil {
		http.Error(w, "Deliverables unavailable", http.StatusInternalServerError)
		return
	}
	for _, d := range deliverables {
		result.Deliverables = append(result.Deliverables, Deliverable{
			Work:      input.Id,
			Id:        int(d.ID),
			Lot:       int(d.LotID),
			Name:      d.Name,
			Ordered:   dayString(d.Ordered),
			Completed: dayString(d.Completed),
		})
	}
	respond(w, result)
}

func (s server) SaveSettings(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input SurveySettings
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
	if input.Version < 0 || input.Version > 2147483647 {
		http.Error(w, "Invalid version", http.StatusBadRequest)
		return
	}
	n, err := q.SaveSettings(ctx, database.SaveSettingsParams{
		WorkID:           job.Work.ID,
		Expected:         int32(input.Version),
		TitleBlock:       input.TitleBlock,
		CoordinateSystem: input.CoordinateSystem,
		HorizontalDatum:  input.HorizontalDatum,
		VerticalDatum:    input.VerticalDatum,
		Units:            input.Units,
		Geoid:            input.Geoid,
		ScaleFactor:      input.ScaleFactor,
		BearingBasis:     input.BearingBasis,
	})
	if err != nil || n != 1 {
		http.Error(w, "Reload survey settings", http.StatusConflict)
		return
	}
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{
			Actor:    e.ID,
			Action:   "survey settings",
			RecordID: job.Work.ID,
			Details:  details,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) AddControl(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input Control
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
	if !reserve(ctx, q, e.ID, "control", input.Key) {
		http.Error(w, "Duplicate control point", http.StatusConflict)
		return
	}
	if input.Id < 0 || input.Id > 2147483647 || input.Version < 0 || input.Version > 2147483647 {
		http.Error(w, "Invalid revision", http.StatusBadRequest)
		return
	}
	var id int32
	if input.Id == 0 {
		id, err = q.AddControl(ctx, database.AddControlParams{
			WorkID:    job.Work.ID,
			Label:     input.Label,
			Benchmark: input.Benchmark,
			Ngs:       input.Ngs,
			Northing:  input.Northing,
			Easting:   input.Easting,
			Elevation: input.Elevation,
			Notes:     input.Notes,
		})
	} else {
		id, err = q.EditControl(ctx, database.EditControlParams{
			ID: int32(input.Id), Version: int32(input.Version),
			WorkID:    job.Work.ID,
			Label:     input.Label,
			Benchmark: input.Benchmark,
			Ngs:       input.Ngs,
			Northing:  input.Northing,
			Easting:   input.Easting,
			Elevation: input.Elevation,
			Notes:     input.Notes,
		})
	}
	if err != nil {
		http.Error(w, "Check for duplicates or more recent changes", http.StatusConflict)
		return
	}
	input.Id = int(id)
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{
			Actor: e.ID, Action: "save control", RecordID: id, Details: details,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var areaPattern = regexp.MustCompile(`^[0-9]+([.][0-9]+)?$`)

func (s server) SaveItem(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input PlatItem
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
	if input.Id < 0 || input.Id > 2147483647 || input.Source < 0 || input.Source > 2147483647 || input.Version < 0 || input.Version > 2147483647 || input.Area != "" && !areaPattern.MatchString(input.Area) {
		http.Error(w, "Invalid plat item", http.StatusBadRequest)
		return
	}
	source := pgtype.Int4{Int32: int32(input.Source), Valid: input.Source != 0}
	var id int32
	if input.Id == 0 {
		if !reserve(ctx, q, e.ID, "plat", input.Key) {
			http.Error(w, "Duplicate item", http.StatusConflict)
			return
		}
		id, err = q.AddItem(ctx, database.AddItemParams{
			WorkID:      job.Work.ID,
			Label:       input.Label,
			Kind:        input.Kind,
			SourceID:    source,
			Details:     input.Details,
			Author:      e.ID,
			Measurement: input.Area,
		})
	} else {
		id, err = q.EditItem(ctx, database.EditItemParams{
			ID:          int32(input.Id),
			Version:     int32(input.Version),
			WorkID:      job.Work.ID,
			Label:       input.Label,
			Kind:        input.Kind,
			SourceID:    source,
			Details:     input.Details,
			Measurement: input.Area,
		})
	}
	if err != nil {
		http.Error(w, "Cannot save plat item", http.StatusConflict)
		return
	}
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{Actor: e.ID, Action: "plat item", RecordID: id, Details: details})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) AddLot(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input Lot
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
	if !reserve(ctx, q, e.ID, "lot", input.Key) {
		http.Error(w, "Duplicate lot", http.StatusConflict)
		return
	}
	if input.Id < 0 || input.Id > 2147483647 || input.Version < 0 || input.Version > 2147483647 {
		http.Error(w, "Invalid revision", http.StatusBadRequest)
		return
	}
	var id int32
	if input.Id == 0 {
		id, err = q.AddLot(ctx, database.AddLotParams{
			WorkID:    job.Work.ID,
			Number:    input.Number,
			HousePlan: input.HousePlan,
			Homeowner: input.Homeowner,
		})
	} else {
		id, err = q.EditLot(ctx, database.EditLotParams{
			ID: int32(input.Id), Version: int32(input.Version),
			WorkID:    job.Work.ID,
			Number:    input.Number,
			HousePlan: input.HousePlan,
			Homeowner: input.Homeowner,
		})
	}
	if err != nil {
		http.Error(w, "Check for duplicates or more recent changes", http.StatusConflict)
		return
	}
	input.Id = int(id)
	details, err := json.Marshal(input)
	if err == nil {
		err = q.Audit(ctx, database.AuditParams{
			Actor: e.ID, Action: "save lot", RecordID: id, Details: details,
		})
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) SaveDeliverable(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "production")
	if !ok {
		return
	}
	var input Deliverable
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
	if input.Id < 0 || input.Id > 2147483647 || input.Lot < 1 || input.Lot > 2147483647 {
		http.Error(w, "Invalid lot or deliverable", http.StatusBadRequest)
		return
	}
	var n int64
	if input.Id == 0 {
		if !reserve(ctx, q, e.ID, "deliverable", input.Key) {
			http.Error(w, "Duplicate deliverable", http.StatusConflict)
			return
		}
		n, err = q.AddDeliverable(ctx, database.AddDeliverableParams{
			WorkID:    job.Work.ID,
			ID:        int32(input.Lot),
			Ordered:   dateValue(input.Ordered),
			Completed: dateValue(input.Completed),
			Name:      input.Name,
		})
	} else {
		if !dateValue(input.Completed).Valid {
			http.Error(w, "Completion date required", http.StatusBadRequest)
			return
		}
		n, err = q.CompleteDeliverable(ctx, database.CompleteDeliverableParams{
			WorkID:    job.Work.ID,
			ID:        int32(input.Id),
			Completed: dateValue(input.Completed),
		})
	}
	if n != 1 {
		http.Error(w, "Check deliverable", http.StatusConflict)
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check the entry and reload before retrying", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

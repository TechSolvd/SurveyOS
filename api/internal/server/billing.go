package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
	"github.com/jackc/pgx/v5/pgtype"
)

// Lock the project before checking balances so payments and archiving cannot race.
func billingAccess(r *http.Request, q *database.Queries, e database.CurrentEmployeeRow, id int, write bool) bool {
	row, err := q.GetWork(r.Context(), int32(id))
	return err == nil && int(row.Work.ID) == id && officeAccess(e, int(row.OfficeID)) && row.Work.Stage != "Proposal" && (!write || row.Work.Stage != "Archived")
}

func (s server) Billing(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	var input WorkID
	if !read(w, r, &input) {
		return
	}
	if !can(e, "accounting") && !can(e, "invoicing") && !can(e, "payments") || !billingAccess(r, s.queries, e, input.Id, false) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	result := Statement{Invoices: []Invoice{}, Payments: []Payment{}}
	invoices, err := s.queries.Invoices(r.Context(), int32(input.Id))
	if err != nil {
		http.Error(w, "Cannot load invoices", http.StatusInternalServerError)
		return
	}
	for _, i := range invoices {
		result.Invoices = append(result.Invoices, Invoice{
			Id:     int(i.ID),
			Number: i.Number,
			Amount: int(i.Amount),
			Paid:   int(i.Paid),
			Due:    i.Due.Time.Format(time.DateOnly),
			Issued: i.Issued.Valid,
		})
	}
	if can(e, "payments") || can(e, "accounting") {
		payments, err := s.queries.Payments(r.Context(), int32(input.Id))
		if err != nil {
			http.Error(w, "Cannot load payments", http.StatusInternalServerError)
			return
		}
		for _, p := range payments {
			result.Payments = append(result.Payments, Payment{
				Id:       int(p.ID),
				Invoice:  int(p.InvoiceID),
				Amount:   int(p.Amount),
				Date:     p.Received.Time.Format(time.RFC3339),
				Reversed: p.Reversed.Valid,
				Reason:   p.Reason,
			})
		}
	}
	respond(w, result)
}

func (s server) AddInvoice(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "invoicing")
	if !ok {
		return
	}
	var input InvoiceDraft
	if !read(w, r, &input) {
		return
	}
	due, err := time.Parse(time.DateOnly, input.Due)
	if err != nil {
		http.Error(w, "Invalid due date", http.StatusBadRequest)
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
	if !billingAccess(r, q, e, input.Work, true) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "invoice", input.Key) {
		http.Error(w, "Duplicate invoice", http.StatusConflict)
		return
	}
	id, err := q.AddInvoice(ctx, database.AddInvoiceParams{
		WorkID: int32(input.Work),
		Number: strings.TrimSpace(input.Number),
		Amount: int64(input.Amount),
		Due:    pgtype.Date{Time: due, Valid: true},
	})
	if err != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "draft invoice",
		RecordID: id,
		Details:  []byte("{}"),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check invoice number and amount", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Issue(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "invoicing")
	if !ok {
		return
	}
	var input InvoiceID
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
	if !billingAccess(r, q, e, input.Work, true) || input.Id <= 0 || input.Id > 2147483647 {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	n, err := q.IssueInvoice(ctx, database.IssueInvoiceParams{ID: int32(input.Id), WorkID: int32(input.Work)})
	if err != nil || n != 1 || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "issue invoice",
		RecordID: int32(input.Id),
		Details:  []byte("{}"),
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Cannot issue invoice", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Pay(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "payments")
	if !ok {
		return
	}
	var input Receipt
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
	if !billingAccess(r, q, e, input.Work, true) || input.Invoice <= 0 || input.Invoice > 2147483647 {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if !reserve(ctx, q, e.ID, "payment", input.Key) {
		http.Error(w, "Duplicate payment", http.StatusConflict)
		return
	}
	_, err = q.RecordPayment(ctx, database.RecordPaymentParams{
		ID:     int32(input.Invoice),
		WorkID: int32(input.Work),
		Actor:  e.ID,
		Cents:  int64(input.Amount),
	})
	if err != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Check invoice and outstanding balance", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) Reverse(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "payments")
	if !ok {
		return
	}
	var input Reversal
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
	if !billingAccess(r, q, e, input.Work, true) || input.Id <= 0 || input.Id > 2147483647 {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	if strings.TrimSpace(input.Reason) == "" {
		http.Error(w, "Provide a reversal reason", http.StatusBadRequest)
		return
	}
	n, err := q.ReversePayment(ctx, database.ReversePaymentParams{
		ID:         int32(input.Id),
		WorkID:     int32(input.Work),
		ReversedBy: pgtype.Int4{Int32: e.ID, Valid: true},
		Reason:     input.Reason,
	})
	details, jsonErr := json.Marshal(input)
	if err != nil || n != 1 || jsonErr != nil || q.Audit(ctx, database.AuditParams{
		Actor:    e.ID,
		Action:   "reverse payment",
		RecordID: int32(input.Id),
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Cannot reverse payment", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s server) BillingProjects(w http.ResponseWriter, r *http.Request) {
	e, ok := s.employee(w, r, "")
	if !ok {
		return
	}
	if !can(e, "accounting") && !can(e, "invoicing") && !can(e, "payments") {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	projects, err := s.queries.BillingProjects(r.Context(), database.BillingProjectsParams{
		Privileged: e.Privileged,
		Offices:    e.Offices,
	})
	if err != nil {
		http.Error(w, "Billing unavailable", http.StatusInternalServerError)
		return
	}
	result := Ledger{Projects: []BillingProject{}}
	for _, p := range projects {
		result.Projects = append(result.Projects, BillingProject{
			Id:       int(p.ID),
			Name:     p.Name,
			Number:   p.Number,
			Archived: p.Stage == "Archived",
		})
	}
	respond(w, result)
}

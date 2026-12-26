package handler

import (
	"regexp"

	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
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
		f.ID, err = q.queries.CreateInvoice(q, repository.CreateInvoiceParams{
			Project: p.ID,
			Number:  f.Number,
			Amount:  f.Amount,
			Due:     f.Due,
			Notes:   f.Notes,
			Issued:  f.Issued,
		})
	} else {
		f.ID, err = q.queries.UpdateInvoice(q, repository.UpdateInvoiceParams{
			Number:   f.Number,
			Amount:   f.Amount,
			Due:      f.Due,
			Notes:    f.Notes,
			Issued:   f.Issued,
			ID:       f.ID,
			Project:  p.ID,
			Revision: f.Revision,
		})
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
	id, err = q.queries.RecordPayment(q, repository.RecordPaymentParams{
		Amount:    f.Amount,
		Paid:      f.Paid,
		Reference: f.Reference,
		Actor:     q.ID,
		Invoice:   f.Invoice,
		Project:   p.ID,
	})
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
	id, err = q.queries.ReversePayment(q, repository.ReversePaymentParams{
		Reason:  f.Reason,
		Actor:   q.ID,
		Payment: f.Payment,
		Project: p.ID,
	})
	if err != nil {
		return 0, err
	}
	return id, q.audit("Payment reversed", id)
}

func (s Server) billingRoutes(r chi.Router) {
	r.Get("/billing", s.handle("", func(q request) (any, error) {
		if !q.can("accounting") && !q.can("invoicing") && !q.can("payments") {
			return nil, forbidden
		}
		return q.queries.ListBilling(q, repository.ListBillingParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
	r.Post("/projects/{id}/invoices", s.handle("invoicing", save(invoice)))
	r.Post("/projects/{id}/payments", s.handle("payments", save(payment)))
	r.Post("/projects/{id}/reversals", s.handle("payments", save(reversal)))
	r.Get("/performance", s.handle("performance", func(q request) (any, error) {
		return q.queries.Performance(q, repository.PerformanceParams{
			Admin:   q.Admin,
			Offices: q.Offices,
		})
	}))
}

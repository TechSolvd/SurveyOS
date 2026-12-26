package handler

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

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
		row, err := q.queries.CreateChangeOrder(q, repository.CreateChangeOrderParams{
			Project: p.ID,
			Zone:    p.Zone,
		})
		f.ID = row.ID
		f.Revision = row.Revision
		if err != nil {
			return 0, err
		}
	}
	f.Revision, err = q.queries.ReviseProposal(q, repository.ReviseProposalParams{
		ID:       f.ID,
		Project:  p.ID,
		Revision: f.Revision,
	})
	if err != nil {
		return 0, err
	}
	if err = q.queries.AddTerms(q, repository.AddTermsParams{
		ID:          f.ID,
		Revision:    f.Revision,
		Scope:       f.Scope,
		Exclusions:  f.Exclusions,
		Assumptions: f.Assumptions,
		Fee:         f.Fee,
		Deposit:     f.Deposit,
		Timeline:    f.Timeline,
		Notes:       f.Notes,
		Actor:       q.ID,
	}); err != nil {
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
	change, err = q.queries.SetProposalStatus(q, repository.SetProposalStatusParams{
		Status:   f.Status,
		ID:       f.ID,
		Project:  p.ID,
		Revision: f.Revision,
	})
	if err != nil {
		return 0, err
	}
	if f.Status != "Sent" {
		if err = q.queries.RecordDecision(q, repository.RecordDecisionParams{
			ID:       f.ID,
			Maker:    f.Maker,
			Decided:  f.Decided,
			Evidence: f.Evidence,
			Actor:    q.ID,
		}); err != nil {
			return 0, err
		}
		// A change order modifies scope only. Acceptance never allocates another job.
		if !change {
			err = q.queries.ActivateProposal(q, repository.ActivateProposalParams{
				Project:  p.ID,
				Accepted: f.Status == "Accepted",
			})
			if err != nil {
				return 0, err
			}
		}
	}
	return f.ID, q.record(p.ID, "Proposal "+f.Status, f)
}

func (s Server) proposalRoutes(r chi.Router) {
	r.Get("/projects/{id}/proposals", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.queries.ListProposals(q, p.ID)
	}))
	r.Post("/projects/{id}/terms", s.handle("operations", save(terms)))
	r.Post("/projects/{id}/decision", s.handle("operations", save(decision)))
	r.Get("/projects/{id}/history", s.handle("operations", func(q request) (any, error) {
		p, err := q.project()
		if err != nil {
			return nil, err
		}
		return q.queries.ListHistory(q, p.ID)
	}))
}

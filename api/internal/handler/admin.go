package handler

import (
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/TechSolvd/SurveyOS/api/internal/repository"
)

type roleForm struct {
	ID, Revision int
	Name         string
	Active       bool
	Permissions  []string
}

func role(q request, f roleForm) (int, error) {
	var id int
	var err error
	if f.ID == 0 {
		if id, err = q.queries.CreateRole(q, repository.CreateRoleParams{
			Name:   f.Name,
			Active: f.Active,
		}); err != nil {
			return 0, err
		}
	} else {
		if id, err = q.queries.UpdateRole(q, repository.UpdateRoleParams{
			Name:     f.Name,
			Active:   f.Active,
			ID:       f.ID,
			Revision: f.Revision,
		}); err != nil {
			return 0, err
		}
		if err := q.queries.ClearGrants(q, id); err != nil {
			return 0, err
		}
		if !f.Active {
			if err := q.queries.RevokeRoleSessions(q, id); err != nil {
				return 0, err
			}
		}
	}
	if err := q.queries.GrantPermissions(q, repository.GrantPermissionsParams{
		ID:          id,
		Permissions: f.Permissions,
	}); err != nil {
		return 0, err
	}
	f.ID = id
	return id, q.audit("Role saved", f)
}

type employeeForm struct {
	ID, Revision, Role                           int
	Name, Initials, Title, Subject, Email, Phone string
	Active                                       bool
	Offices                                      []int
}

func employee(q request, f employeeForm) (int, error) {
	// Serialize changes to the administrator count, including simultaneous demotions.
	if err := q.queries.LockEmployees(q); err != nil {
		return 0, err
	}
	privileged, err := q.queries.IsPrivilegedRole(q, f.Role)
	if err != nil {
		return 0, err
	}
	if !q.Admin && (privileged || q.ID == f.ID) {
		return 0, forbidden
	}
	if !q.Admin {
		// Delegated employee managers cannot use a second identity to expand their access.
		allowed, err := q.queries.MayManageRole(q, repository.MayManageRoleParams{Actor: q.ID, Target: f.Role})
		if err != nil {
			return 0, err
		}
		if !allowed {
			return 0, forbidden
		}
	}
	var id int
	if f.ID == 0 {
		id, err = q.queries.CreateEmployee(q, repository.CreateEmployeeParams{
			Name:     f.Name,
			Initials: f.Initials,
			Title:    f.Title,
			Subject:  f.Subject,
			Email:    f.Email,
			Phone:    f.Phone,
			Role:     f.Role,
			Active:   f.Active,
		})
	} else {
		row, lookupErr := q.queries.EmployeeIdentity(q, f.ID)
		if lookupErr != nil {
			return 0, lookupErr
		}
		if !q.Admin && (row.Privileged || row.Subject != f.Subject) {
			return 0, forbidden
		}
		id, err = q.queries.UpdateEmployee(q, repository.UpdateEmployeeParams{
			Name:     f.Name,
			Initials: f.Initials,
			Title:    f.Title,
			Subject:  f.Subject,
			Email:    f.Email,
			Phone:    f.Phone,
			Role:     f.Role,
			Active:   f.Active,
			ID:       f.ID,
			Revision: f.Revision,
		})
		if err == nil && (!f.Active || row.Subject != f.Subject) {
			err = q.queries.RevokeSessions(q, id)
		}
	}
	if err != nil {
		return 0, err
	}
	var remains bool
	if remains, err = q.queries.HasAdministrator(q); err != nil {
		return 0, err
	}
	if !remains {
		return 0, invalid("Keep at least one active SuperUser.")
	}
	if err = q.queries.ClearMemberships(q, id); err != nil {
		return 0, err
	}
	if err = q.queries.AddMemberships(q, repository.AddMembershipsParams{
		ID:      id,
		Offices: f.Offices,
	}); err != nil {
		return 0, err
	}
	return id, q.audit("Employee access saved", map[string]any{"id": id, "role": f.Role, "active": f.Active, "offices": f.Offices})
}

type officeForm struct {
	ID, Revision        int
	Name, Address, Zone string
}

func office(q request, f officeForm) (int, error) {
	if _, err := time.LoadLocation(f.Zone); err != nil || f.Zone == "" || f.Zone == "Local" {
		return 0, invalid("Use an IANA time zone such as America/New_York.")
	}
	var id int
	if f.ID == 0 {
		id, err := q.queries.CreateOffice(q, repository.CreateOfficeParams{
			Name:    f.Name,
			Address: f.Address,
			Zone:    f.Zone,
		})
		return id, err
	}
	id, err := q.queries.UpdateOffice(q, repository.UpdateOfficeParams{
		Name:     f.Name,
		Address:  f.Address,
		Zone:     f.Zone,
		ID:       f.ID,
		Revision: f.Revision,
	})
	return id, err
}

type (
	companyForm struct {
		Name, Contact, Business string
		Revision                int
	}
	hrForm struct {
		Employee       int
		Recorded, Note string
	}
	identityForm struct {
		Issuer, Client, Secret string
		Revision               int
	}
)

func (s Server) adminRoutes(r chi.Router) {
	r.Get("/roles", s.handle("employees", func(q request) (any, error) {
		return q.queries.ListRoles(q, q.Admin)
	}))
	r.Get("/permissions", s.handle("application", func(q request) (any, error) { return q.queries.ListPermissions(q) }))
	r.Post("/roles", s.handle("application", save(role)))
	r.Get("/employees", s.handle("employees", func(q request) (any, error) {
		return q.queries.ListEmployees(q, q.Admin)
	}))
	r.Post("/employees", s.handle("employees", save(employee)))
	r.Get("/offices", s.handle("", func(q request) (any, error) {
		return q.queries.ListOffices(q, repository.ListOfficesParams{
			AllOffices: q.can("company") || q.can("employees"),
			Offices:    q.Offices,
		})
	}))
	r.Post("/offices", s.handle("company", save(office)))
	r.Get("/company", s.handle("company", func(q request) (any, error) { return q.queries.GetCompany(q) }))
	r.Post("/company", s.handle("company", save(func(q request, f companyForm) (int, error) {
		rev, err := q.queries.UpdateCompany(q, repository.UpdateCompanyParams{
			Name:     f.Name,
			Contact:  f.Contact,
			Business: f.Business,
			Revision: f.Revision,
		})
		return rev, err
	})))
	r.Get("/hr/staff", s.handle("hr", func(q request) (any, error) { return q.queries.ListStaff(q) }))
	r.Get("/hr", s.handle("hr", func(q request) (any, error) {
		return q.queries.ListHR(q)
	}))
	r.Post("/hr", s.handle("hr", save(func(q request, f hrForm) (int, error) {
		id, err := q.queries.CreateHR(q, repository.CreateHRParams{
			Employee: f.Employee,
			Recorded: f.Recorded,
			Note:     f.Note,
		})
		return id, err
	})))
	r.Get("/identity", s.handle("application", func(q request) (any, error) { return q.queries.IdentitySettings(q) }))
	r.Post("/identity", s.handle("application", save(func(q request, f identityForm) (int, error) {
		if !validIssuer(f.Issuer) || f.Secret == "" || f.Client == "" {
			return 0, invalid("Enter HTTPS issuer and client credentials.")
		}
		rev, err := q.queries.UpdateIdentity(q, repository.UpdateIdentityParams{
			Client:   f.Client,
			Secret:   s.vault().Seal(nil, nil, []byte(f.Secret), []byte("oidc")),
			Revision: f.Revision,
			Issuer:   f.Issuer,
		})
		if err != nil {
			return 0, err
		}
		if err = q.queries.RevokeAllSessions(q); err != nil {
			return 0, err
		}
		return rev, q.audit("OIDC client changed", rev)
	})))
}

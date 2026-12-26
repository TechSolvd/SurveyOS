package main

import (
	"time"

	"github.com/TechSolvd/SurveyOS/api/internal/access"

	"github.com/go-chi/chi/v5"
)

type roleForm struct {
	ID, Revision int
	Name         string
	Active       bool
	Permissions  []string
}

func role(q request, f roleForm) (int, error) {
	var id int
	if f.ID == 0 {
		if err := q.row("insert into roles(name,active) values($1,$2) returning id", f.Name, f.Active).Scan(&id); err != nil {
			return 0, err
		}
	} else {
		if err := q.row("update roles set name=$1,active=$2,revision=revision+1 where id=$3 and revision=$4 and not privileged returning id", f.Name, f.Active, f.ID, f.Revision).Scan(&id); err != nil {
			return 0, err
		}
		if err := q.exec("delete from grants where role_id=$1", id); err != nil {
			return 0, err
		}
		if !f.Active {
			if err := q.exec("delete from sessions using employees where employee=employees.id and role_id=$1", id); err != nil {
				return 0, err
			}
		}
	}
	if err := q.exec("insert into grants select $1,unnest($2::text[])", id, f.Permissions); err != nil {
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
	if err := q.exec("lock table employees in share row exclusive mode"); err != nil {
		return 0, err
	}
	var privileged bool
	err := q.row("select privileged from roles where id=$1 and active for share", f.Role).Scan(&privileged)
	if err != nil {
		return 0, err
	}
	if !q.Admin && (privileged || q.ID == f.ID) {
		return 0, forbidden
	}
	if !q.Admin {
		// Delegated employee managers cannot use a second identity to expand their access.
		allowed, err := access.New(q.tx).MayManageRole(q, access.MayManageRoleParams{Actor: int32(q.ID), Target: int32(f.Role)})
		if err != nil {
			return 0, err
		}
		if !allowed {
			return 0, forbidden
		}
	}
	var id int
	if f.ID == 0 {
		err = q.row(`insert into employees(name,initials,title,subject,email,phone,role_id,active)
 values($1,$2,$3,$4,$5,$6,$7,$8) returning id`, f.Name, f.Initials, f.Title, f.Subject, f.Email, f.Phone, f.Role, f.Active).Scan(&id)
	} else {
		var oldSubject string
		var protected bool
		err = q.row("select subject,privileged from employees join roles on roles.id=role_id where employees.id=$1", f.ID).Scan(&oldSubject, &protected)
		if err != nil {
			return 0, err
		}
		if !q.Admin && (protected || oldSubject != f.Subject) {
			return 0, forbidden
		}
		err = q.row(`update employees set name=$1,initials=$2,title=$3,subject=$4,email=$5,phone=$6,role_id=$7,active=$8,revision=revision+1
 where id=$9 and revision=$10 returning id`, f.Name, f.Initials, f.Title, f.Subject, f.Email, f.Phone, f.Role, f.Active, f.ID, f.Revision).Scan(&id)
		if err == nil && (!f.Active || oldSubject != f.Subject) {
			err = q.exec("delete from sessions where employee=$1", id)
		}
	}
	if err != nil {
		return 0, err
	}
	var remains bool
	if err = q.row("select exists(select from employees e join roles r on r.id=role_id where privileged and e.active)").Scan(&remains); err != nil {
		return 0, err
	}
	if !remains {
		return 0, invalid("Keep at least one active SuperUser.")
	}
	if err = q.exec("delete from memberships where employee=$1", id); err != nil {
		return 0, err
	}
	if err = q.exec("insert into memberships select $1,unnest($2::int[])", id, f.Offices); err != nil {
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
		returning := q.row("insert into offices(name,address,zone) values($1,$2,$3) returning id", f.Name, f.Address, f.Zone).Scan(&id)
		return id, returning
	}
	err := q.row("update offices set name=$1,address=$2,zone=$3,revision=revision+1 where id=$4 and revision=$5 returning id", f.Name, f.Address, f.Zone, f.ID, f.Revision).Scan(&id)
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

func (s server) adminRoutes(r chi.Router) {
	r.Get("/roles", s.handle("employees", func(q request) (any, error) {
		return q.list("select *,array(select code from grants where role_id=roles.id) permissions from roles where $1 or not privileged order by name", q.Admin)
	}))
	r.Get("/permissions", s.handle("application", func(q request) (any, error) { return q.list("select code from permissions order by code") }))
	r.Post("/roles", s.handle("application", save(role)))
	r.Get("/employees", s.handle("employees", func(q request) (any, error) {
		return q.list(`select e.*,e.role_id as role,array(select office from memberships where employee=e.id) offices
 from employees e join roles r on r.id=e.role_id where $1 or not privileged order by e.name`, q.Admin)
	}))
	r.Post("/employees", s.handle("employees", save(employee)))
	r.Get("/offices", s.handle("", func(q request) (any, error) {
		return q.list("select * from offices where $1 or id=any($2) order by name", q.can("company") || q.can("employees"), q.Offices)
	}))
	r.Post("/offices", s.handle("company", save(office)))
	r.Get("/company", s.handle("company", func(q request) (any, error) { return q.list("select * from company") }))
	r.Post("/company", s.handle("company", save(func(q request, f companyForm) (int, error) {
		var rev int
		err := q.row("update company set name=$1,contact=$2,business=$3,revision=revision+1 where revision=$4 returning revision", f.Name, f.Contact, f.Business, f.Revision).Scan(&rev)
		return rev, err
	})))
	r.Get("/hr/staff", s.handle("hr", func(q request) (any, error) { return q.list("select id,name from employees order by name") }))
	r.Get("/hr", s.handle("hr", func(q request) (any, error) {
		return q.list("select hr.*,e.name from hr join employees e on e.id=employee order by recorded desc")
	}))
	r.Post("/hr", s.handle("hr", save(func(q request, f hrForm) (int, error) {
		var id int
		err := q.row("insert into hr(employee,recorded,note) values($1,$2,$3) returning id", f.Employee, f.Recorded, f.Note).Scan(&id)
		return id, err
	})))
	r.Get("/identity", s.handle("application", func(q request) (any, error) { return q.list("select issuer,client,revision from identity_config") }))
	r.Post("/identity", s.handle("application", save(func(q request, f identityForm) (int, error) {
		if !validIssuer(f.Issuer) || f.Secret == "" || f.Client == "" {
			return 0, invalid("Enter HTTPS issuer and client credentials.")
		}
		var rev int
		err := q.row("update identity_config set client=$1,secret=$2,revision=revision+1 where revision=$3 and issuer=$4 returning revision", f.Client, s.vault().Seal(nil, nil, []byte(f.Secret), []byte("oidc")), f.Revision, f.Issuer).Scan(&rev)
		if err != nil {
			return 0, err
		}
		if err = q.exec("delete from sessions"); err != nil {
			return 0, err
		}
		return rev, q.audit("OIDC client changed", rev)
	})))
}

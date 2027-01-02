package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/TechSolvd/SurveyOS/api/internal/database"
)

func (s server) Roles(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.employee(w, r, "application"); !ok {
		return
	}
	ctx := r.Context()
	roles, err := s.queries.ListRoles(ctx)
	if err != nil {
		http.Error(w, "Cannot load roles", http.StatusInternalServerError)
		return
	}
	permissions, err := s.queries.ListPermissions(ctx)
	if err != nil {
		http.Error(w, "Cannot load permissions", http.StatusInternalServerError)
		return
	}
	access := Access{Permissions: permissions}
	for _, role := range roles {
		access.Roles = append(access.Roles, Role{
			Id:          int(role.ID),
			Name:        role.Name,
			Active:      role.Active,
			Privileged:  role.Privileged,
			Version:     int(role.Version),
			Permissions: role.Permissions,
		})
	}
	respond(w, access)
}

func (s server) SaveRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := s.employee(w, r, "application")
	if !ok {
		return
	}
	var role Role
	if !read(w, r, &role) {
		return
	}
	role.Name = strings.TrimSpace(role.Name)
	if role.Privileged || role.Name == "" || role.Id < 0 || role.Id > 2147483647 || role.Version < 0 || role.Version > 2147483647 {
		http.Error(w, "Invalid role", http.StatusBadRequest)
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
	if q.LockAccess(ctx) != nil {
		http.Error(w, "Access unavailable", http.StatusServiceUnavailable)
		return
	}
	actor, err = q.CurrentEmployee(ctx, sessionDigest(r))
	if err != nil || !actor.Privileged {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	var id int32
	if role.Id == 0 {
		id, err = q.CreateRole(ctx, database.CreateRoleParams{Name: role.Name, Active: role.Active})
	} else {
		id, err = q.UpdateRole(ctx, database.UpdateRoleParams{
			ID:      int32(role.Id),
			Name:    role.Name,
			Active:  role.Active,
			Version: int32(role.Version),
		})
	}
	if err != nil {
		http.Error(w, "Duplicate, protected or outdated role", http.StatusConflict)
		return
	}
	if err = q.ClearPermissions(ctx, id); err != nil {
		http.Error(w, "Cannot update permissions", http.StatusInternalServerError)
		return
	}
	for _, p := range role.Permissions {
		if err = q.GrantPermission(ctx, database.GrantPermissionParams{RoleID: id, Permission: p}); err != nil {
			http.Error(w, "Invalid permission", http.StatusBadRequest)
			return
		}
	}
	if !role.Active {
		if err = q.RevokeRoleSessions(ctx, id); err != nil {
			http.Error(w, "Cannot revoke access", http.StatusInternalServerError)
			return
		}
	}
	details, err := json.Marshal(role)
	if err != nil {
		http.Error(w, "Invalid role", http.StatusBadRequest)
		return
	}
	if q.Audit(ctx, database.AuditParams{
		Actor:    actor.ID,
		Action:   "save role",
		RecordID: id,
		Details:  details,
	}) != nil || tx.Commit(ctx) != nil {
		http.Error(w, "Role not saved", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

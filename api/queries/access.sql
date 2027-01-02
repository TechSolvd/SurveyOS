-- name: Bootstrap :one
INSERT INTO employees(subject,name,initials,title,email,role_id)
SELECT $1,$2,$3,'IT',$4,id FROM roles
WHERE privileged AND NOT EXISTS (SELECT FROM employees)
RETURNING id;

-- name: LockAccess :exec
LOCK TABLE employees, roles IN SHARE ROW EXCLUSIVE MODE;

-- Lock identity rows so concurrent deactivation cannot leave a new session behind.

-- name: StartSession :one
INSERT INTO sessions(digest,employee_id,expires)
SELECT $1,e.id,now()+make_interval(hours => coalesce((SELECT session_hours FROM authentication),8))
FROM employees e JOIN roles r ON e.role_id=r.id
WHERE e.subject=$2 AND e.active AND r.active FOR SHARE OF e,r
RETURNING employee_id;

-- name: EndSession :exec
DELETE FROM sessions WHERE digest=$1;

-- name: CurrentEmployee :one
SELECT e.id,e.name,r.privileged,
    ARRAY(SELECT permission FROM role_permissions WHERE role_id=r.id ORDER BY permission)::text[] AS permissions,
    ARRAY(SELECT office_id FROM memberships WHERE employee_id=e.id ORDER BY office_id)::int[] AS offices
FROM sessions s JOIN employees e ON s.employee_id=e.id JOIN roles r ON e.role_id=r.id
WHERE s.digest=$1 AND s.expires>now() AND e.active AND r.active;

-- name: ListRoles :many
SELECT r.*,ARRAY(SELECT permission FROM role_permissions WHERE role_id=r.id ORDER BY permission)::text[] AS permissions
FROM roles r ORDER BY r.name;

-- name: ListPermissions :many
SELECT name FROM permissions ORDER BY name;

-- name: CreateRole :one
INSERT INTO roles(name,active) VALUES($1,$2) RETURNING id;

-- name: UpdateRole :one
UPDATE roles SET name=$1, active=$2, version=version+1
WHERE id=$3 AND version=$4 AND NOT privileged RETURNING id;

-- name: ClearPermissions :exec
DELETE FROM role_permissions WHERE role_id=$1;

-- name: GrantPermission :exec
INSERT INTO role_permissions(role_id,permission) VALUES($1,$2);

-- name: RevokeRoleSessions :exec
DELETE FROM sessions WHERE employee_id IN (SELECT id FROM employees WHERE role_id=$1);

-- name: Audit :exec
INSERT INTO audit(actor,action,record_id,details) VALUES ($1,$2,$3,$4);

-- name: CreateRole :one
INSERT INTO roles (name, active)
VALUES (@name::text, @active::boolean)
RETURNING id;

-- name: UpdateRole :one
UPDATE roles
SET name = @name::text, active = @active::boolean, revision = revision + 1
WHERE id = @id::integer AND revision = @revision::integer AND NOT privileged
RETURNING id;

-- name: ClearGrants :exec
DELETE FROM grants
WHERE role_id = @id::integer;

-- name: RevokeRoleSessions :exec
DELETE FROM sessions USING employees
WHERE employee = employees.id AND role_id = @id::integer;

-- name: GrantPermissions :exec
INSERT INTO grants SELECT @id::integer, unnest(@permissions::text[]);

-- name: LockEmployees :exec
LOCK TABLE employees IN SHARE ROW EXCLUSIVE MODE;

-- name: IsPrivilegedRole :one
SELECT privileged
FROM roles
WHERE id = @role::integer AND active FOR SHARE;

-- name: CreateEmployee :one
INSERT INTO employees (name, initials, title, subject, email, phone, role_id, active)
VALUES (@name::text, @initials::text, @title::text, @subject::text, @email::text, @phone::text,
    @role::integer, @active::boolean)
RETURNING id;

-- name: EmployeeIdentity :one
SELECT subject, privileged
FROM employees
    JOIN roles ON roles.id = role_id
WHERE employees.id = @id::integer;

-- name: UpdateEmployee :one
UPDATE employees
SET name = @name::text, initials = @initials::text, title = @title::text, subject = @subject::text,
    email = @email::text, phone = @phone::text, role_id = @role::integer, active = @active::boolean,
    revision = revision + 1
WHERE id = @id::integer AND revision = @revision::integer
RETURNING id;

-- name: RevokeSessions :exec
DELETE FROM sessions
WHERE employee = @id::integer;

-- name: HasAdministrator :one
SELECT EXISTS (SELECT 1 FROM employees e
    JOIN roles r ON r.id = role_id
WHERE privileged AND e.active);

-- name: ClearMemberships :exec
DELETE FROM memberships
WHERE employee = @id::integer;

-- name: AddMemberships :exec
INSERT INTO memberships SELECT @id::integer, unnest(@offices::int[]);

-- name: CreateOffice :one
INSERT INTO offices (name, address, zone)
VALUES (@name::text, @address::text, @zone::text)
RETURNING id;

-- name: UpdateOffice :one
UPDATE offices
SET name = @name::text, address = @address::text, zone = @zone::text, revision = revision + 1
WHERE id = @id::integer AND revision = @revision::integer
RETURNING id;

-- name: ListRoles :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT *, array(SELECT code
    FROM grants
    WHERE role_id = roles.id) permissions
    FROM roles
    WHERE @admin::boolean OR NOT privileged
    ORDER BY name
) AS item;

-- name: ListPermissions :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT code
    FROM permissions
    ORDER BY code
) AS item;

-- name: ListEmployees :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT e.*, e.role_id AS role, array(SELECT office
    FROM memberships
    WHERE employee = e.id) offices
    FROM employees e
        JOIN roles r ON r.id = e.role_id
    WHERE @admin::boolean OR NOT privileged
    ORDER BY e.name
) AS item;

-- name: ListOffices :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT *
    FROM offices
    WHERE @all_offices::boolean OR id = ANY(@offices::int[])
    ORDER BY name
) AS item;

-- name: GetCompany :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT *
    FROM company
) AS item;

-- name: UpdateCompany :one
UPDATE company
SET name = @name::text, contact = @contact::text, business = @business::text, revision = revision + 1
WHERE revision = @revision::integer
RETURNING revision;

-- name: ListStaff :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT id, name
    FROM employees
    ORDER BY name
) AS item;

-- name: ListHR :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT hr.*, e.name
    FROM hr
        JOIN employees e ON e.id = employee
    ORDER BY recorded DESC
) AS item;

-- name: CreateHR :one
INSERT INTO hr (employee, recorded, note)
VALUES (@employee::integer, @recorded::text::date,
    @note::text)
RETURNING id;

-- name: IdentitySettings :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT issuer, client, revision
    FROM identity_config
) AS item;

-- name: UpdateIdentity :one
UPDATE identity_config
SET client = @client::text, secret = @secret::bytea, revision = revision + 1
WHERE revision = @revision::integer AND issuer = @issuer::text
RETURNING revision;

-- name: RevokeAllSessions :exec
DELETE FROM sessions;

-- name: IsMember :one
SELECT EXISTS (SELECT 1 FROM memberships m
    JOIN employees e ON e.id = m.employee
WHERE employee = @employee::integer AND office = @office::integer AND active);

-- name: RemoveAssignment :exec
DELETE FROM assignments
WHERE project = @project::integer AND employee = @employee::integer AND responsibility = @responsibility::text;

-- name: Assign :exec
INSERT INTO assignments (project, employee, responsibility)
VALUES (@project::integer,
    @employee::integer, @responsibility::text);

-- name: CreateTask :one
INSERT INTO tasks (project, employee, description, due)
VALUES (@project::integer,
    @employee::integer, @description::text, sqlc.narg(due)::text::date)
RETURNING id;

-- name: ResolveTask :one
UPDATE tasks
SET status = @status::text
WHERE id = @id::integer AND project = @project::integer AND status = 'Open' AND @status::text IN
    ('Completed', 'Cancelled')
RETURNING id;

-- name: UpdateProgress :one
UPDATE projects
SET deadline = sqlc.narg(deadline)::text::date, hours = sqlc.narg(hours)::text::numeric, points = sqlc.narg(points)::integer, collected = sqlc.narg(collected)::integer, revision = revision + 1
WHERE id = @project::integer AND revision = @revision::integer
RETURNING id;

-- name: ListDirectory :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT e.id, e.name, e.initials, m.office
    FROM employees e
        JOIN memberships m ON m.employee = e.id
    WHERE e.active AND (@admin::boolean OR office = ANY(@offices::int[]))
    ORDER BY e.name
) AS item;

-- name: ListTasks :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT t.*, e.name, t.due<(now() AT TIME ZONE o.zone)::date overdue
    FROM tasks t
        JOIN employees e ON e.id = t.employee
        JOIN projects p ON p.id = t.project
        JOIN clients c ON c.id = p.client
        JOIN offices o ON o.id = c.office
    WHERE @admin::boolean OR c.office = ANY(@offices::int[])
    ORDER BY due
) AS item;

-- name: ListAssignments :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT a.*, e.name
    FROM assignments a
        JOIN employees e ON e.id = a.employee
        JOIN projects p ON p.id = a.project
        JOIN clients c ON c.id = p.client
    WHERE @admin::boolean OR c.office = ANY(@offices::int[])
) AS item;

-- name: CreateUpdate :exec
INSERT INTO updates (project, status, body, visible)
VALUES (@project::integer, @status::text,
    @body::text, @visible::boolean);

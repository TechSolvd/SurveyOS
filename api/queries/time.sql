-- name: FindEntry :one
SELECT id
FROM current_effort
WHERE employee = @actor::integer AND project = @project::integer AND id = sqlc.narg(replaces)::integer;

-- name: RecordTime :one
INSERT INTO effort (project, employee, worked, activity, hours, billable, notes, replaces)
VALUES (@project::integer, @actor::integer, @worked::text::date, @activity::text,
    @hours::text::numeric, @billable::boolean, @notes::text, sqlc.narg(replaces)::integer)
RETURNING id;

-- name: ListTime :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT t.*, e.name
    FROM current_effort t
        JOIN employees e ON e.id = t.employee
        JOIN projects p ON p.id = t.project
        JOIN clients c ON c.id = p.client
    WHERE (@admin::boolean OR c.office = ANY(@offices::int[])) AND (@all_time::boolean OR employee = @actor::integer)
    ORDER BY worked DESC
) AS item;

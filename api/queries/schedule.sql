-- name: ScheduleVisit :one
INSERT INTO visits (project, activity, location, starts, ends, visible)
VALUES (@project::integer, @activity::text, @location::text, @starts::text::timestamp AT TIME ZONE
    @zone::text, @ends::text::timestamp AT TIME ZONE @zone::text, @visible::boolean)
RETURNING id;

-- name: ReserveCrew :exec
INSERT INTO crew (visit, employee, starts, ends) SELECT id, @employee::integer, starts, ends
FROM visits
WHERE id = @id::integer;

-- name: UpdateVisit :one
UPDATE visits
SET status = @status::text
WHERE id = @id::integer AND project = @project::integer AND status IN ('Planned', 'Confirmed') AND
    @status::text IN ('Confirmed', 'Completed', 'Cancelled')
RETURNING id;

-- name: ReleaseCrew :exec
UPDATE crew
SET reserved = FALSE
WHERE visit = @id::integer;

-- name: ListSchedule :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT v.*, o.zone, v.starts AT TIME ZONE o.zone local_start, v.ends AT TIME ZONE o.zone local_end,
    array(SELECT e.name
    FROM crew k
        JOIN employees e ON e.id = k.employee
    WHERE visit = v.id) crew
    FROM visits v
        JOIN projects p ON p.id = v.project
        JOIN clients c ON c.id = p.client
        JOIN offices o ON o.id = c.office
    WHERE @admin::boolean OR c.office = ANY(@offices::int[])
    ORDER BY starts
) AS item;

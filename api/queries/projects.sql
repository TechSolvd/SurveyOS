-- name: LockProject :one
SELECT p.id, c.office, p.client, p.revision, p.stage, o.zone, p.held, p.archived
FROM projects p
    JOIN clients c ON c.id = p.client
    JOIN offices o ON o.id = c.office
WHERE p.id = @project::integer FOR UPDATE OF p;

-- name: RecordHistory :exec
INSERT INTO history (project, actor, action, details)
VALUES (@project::integer, @actor::integer,
    @action::text, @details::jsonb);

-- name: ListProjects :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT p.*, CASE WHEN stage IN ('Proposed', 'Rejected') THEN 'P-' ELSE '' END||p.number display,
    s.name, s.address, s.parcel, s.service, c.name customer, c.office, o.zone, v.viewed,
    current_date-created::date age, current_date-entered::date stage_days
    FROM projects p
        JOIN sites s ON s.id = p.site
        JOIN clients c ON c.id = p.client
        JOIN offices o ON o.id = c.office
        LEFT JOIN recent v ON v.project = p.id AND v.employee = @actor::integer
    WHERE @admin::boolean OR c.office = ANY(@offices::int[])
    ORDER BY p.id DESC
) AS item;

-- name: RecordView :exec
INSERT INTO recent (employee, project) SELECT @actor::integer, p.id
FROM projects p
    JOIN clients c ON c.id = p.client
WHERE p.id = @project::integer AND (@admin::boolean OR c.office = ANY(@offices::int[]))
ON CONFLICT (employee, project) DO UPDATE
SET viewed = now();

-- name: RestoreProject :exec
UPDATE projects
SET archived = FALSE, revision = revision + 1
WHERE id = @project::integer;

-- name: BillingUnresolved :one
SELECT EXISTS (SELECT 1 FROM balances
WHERE project = @project::integer AND (issued IS NULL OR outstanding<>0));

-- name: ArchiveProject :exec
UPDATE projects
SET archived = TRUE, revision = revision + 1
WHERE id = @project::integer;

-- name: ToggleHold :exec
UPDATE projects
SET held = NOT held, revision = revision + 1
WHERE id = @project::integer;

-- name: HasOpenWork :one
SELECT (EXISTS (SELECT 1 FROM tasks
WHERE project = @project::integer AND status = 'Open') OR
EXISTS (SELECT 1 FROM visits
WHERE project = @project::integer AND status IN ('Planned', 'Confirmed')))::boolean AS outstanding;

-- name: ChangeStage :exec
UPDATE projects
SET stage = @stage::text, held = FALSE, entered = now(), closed = CASE WHEN @closing::boolean THEN
    now() END, revision = revision + 1
WHERE id = @project::integer;

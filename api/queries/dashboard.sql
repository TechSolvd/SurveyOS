-- name: Remember :exec
INSERT INTO recent_projects(employee_id,work_id) VALUES ($1,$2)
ON CONFLICT(employee_id,work_id) DO UPDATE SET viewed=now();

-- name: Recent :many
SELECT work_id FROM recent_projects WHERE employee_id=$1 ORDER BY viewed DESC;

-- name: MyAssignments :many
SELECT work_id FROM assignments WHERE employee_id=$1;

-- name: MyTasks :many
SELECT * FROM tasks WHERE employee_id=$1 AND status='Open' ORDER BY due;

-- name: MyVisits :many
SELECT v.* FROM visits v JOIN crew c ON c.visit_id=v.id
WHERE c.employee_id=$1 AND v.ends>now() AND v.status IN ('Planned','Confirmed') ORDER BY starts;

-- name: ProjectProgress :many
SELECT w.id AS work_id,p.estimated_minutes,p.estimated_points,p.collected_points,p.start_date,p.completion_date,p.target_date,coalesce(p.version,0)::int AS version,coalesce((SELECT sum(minutes) FROM time_entries t
 WHERE t.work_id=w.id AND activity='Fieldwork'),0)::bigint AS actual
FROM work w LEFT JOIN progress p ON w.id=p.work_id JOIN sites s ON s.id=w.site_id
WHERE w.stage<>'Proposal' AND (sqlc.arg(privileged)::boolean OR s.office_id=ANY(sqlc.arg(offices)::int[]));

-- name: SaveProgress :execrows
INSERT INTO progress(work_id,estimated_minutes,estimated_points,collected_points,start_date,completion_date,target_date)
VALUES($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT(work_id) DO UPDATE SET estimated_minutes=$2,estimated_points=$3,collected_points=$4,
start_date=$5,completion_date=$6,target_date=$7,version=progress.version+1
WHERE progress.version=sqlc.arg(expected)::int;

-- name: Performance :one
WITH visible AS (
 SELECT w.id,w.stage FROM work w JOIN sites s ON s.id=w.site_id
 WHERE sqlc.arg(privileged)::boolean OR s.office_id=ANY(sqlc.arg(offices)::int[])
), issued AS (
 SELECT i.* FROM invoices i JOIN visible v ON v.id=i.work_id WHERE i.issued IS NOT NULL
)
SELECT
 (SELECT count(*) FROM visible WHERE stage NOT IN ('Completed','Cancelled','Archived','Proposal'))::bigint AS active,
 (SELECT coalesce(sum(fee),0) FROM proposals p JOIN visible v ON v.id=p.work_id WHERE status IN ('Draft','Sent'))::bigint AS pipeline,
 (SELECT coalesce(sum(fee),0) FROM proposals p JOIN visible v ON v.id=p.work_id WHERE status='Accepted')::bigint AS accepted,
 (SELECT coalesce(sum(amount),0) FROM issued)::bigint AS invoiced,
 (SELECT coalesce(sum(p.amount),0) FROM payments p JOIN issued i ON p.invoice_id=i.id WHERE reversed IS NULL)::bigint AS received,
 (SELECT coalesce(sum(minutes),0) FROM time_entries t JOIN visible v ON v.id=t.work_id)::bigint AS minutes;

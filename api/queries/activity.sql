-- name: AvailableStaff :many
SELECT e.id,e.name,e.initials FROM employees e JOIN roles r ON r.id=e.role_id
WHERE e.active AND r.active AND (r.privileged OR EXISTS(
 SELECT FROM memberships m WHERE m.employee_id=e.id AND m.office_id=$1))
ORDER BY e.id;

-- name: Assign :exec
INSERT INTO assignments(work_id,employee_id,responsibility) VALUES($1,$2,$3);

-- name: Assignments :many
SELECT a.*,e.name FROM assignments a JOIN employees e ON e.id=a.employee_id
WHERE work_id=$1 ORDER BY responsibility,e.name;

-- name: AddTask :exec
INSERT INTO tasks(work_id,employee_id,description,due) VALUES($1,$2,$3,$4);

-- name: Tasks :many
SELECT t.*,e.name FROM tasks t JOIN employees e ON e.id=t.employee_id
WHERE work_id=$1 ORDER BY due;

-- name: CloseTask :execrows
UPDATE tasks SET status=$1 WHERE id=$2 AND work_id=$3 AND status='Open';

-- name: Outstanding :one
SELECT EXISTS(SELECT FROM tasks WHERE tasks.work_id=$1 AND status='Open')
 OR EXISTS(SELECT FROM visits WHERE visits.work_id=$1 AND status IN ('Planned','Confirmed')) AS pending;

-- name: AddVisit :one
INSERT INTO visits(work_id,activity,starts,ends) VALUES($1,$2,$3,$4) RETURNING id;

-- name: LockCrew :many
SELECT id FROM employees WHERE id=ANY($1::int[]) ORDER BY id FOR UPDATE;

-- name: ReserveCrew :execrows
INSERT INTO crew(employee_id,visit_id)
SELECT sqlc.arg(employee)::int,v.id FROM visits v WHERE v.id=$1 AND NOT EXISTS(
 SELECT FROM crew c JOIN visits busy ON busy.id=c.visit_id
 WHERE c.employee_id=sqlc.arg(employee)::int AND busy.status IN ('Planned','Confirmed')
 AND busy.starts<v.ends AND busy.ends>v.starts);

-- name: Visits :many
SELECT v.*,string_agg(e.name,', ' ORDER BY e.name)::text AS names
FROM visits v JOIN crew c ON c.visit_id=v.id JOIN employees e ON e.id=c.employee_id
WHERE work_id=$1 GROUP BY v.id ORDER BY v.starts;

-- name: UpdateVisit :execrows
UPDATE visits SET status=$1 WHERE id=$2 AND work_id=$3 AND status IN ('Planned','Confirmed') AND status<>$1;

-- name: RecordTime :one
INSERT INTO time_entries(work_id,employee_id,day,activity,minutes,billable)
VALUES($1,$2,$3,$4,$5,$6) RETURNING id;

-- name: CorrectTime :one
UPDATE time_entries SET day=$1,activity=$2,minutes=$3,billable=$4,version=version+1
WHERE id=$5 AND version=$6 AND work_id=$7 AND employee_id=$8 RETURNING id;

-- name: Times :many
SELECT t.*,e.name FROM time_entries t JOIN employees e ON t.employee_id=e.id
WHERE work_id=$1 AND (employee_id=$2 OR sqlc.arg(all_staff)::boolean) ORDER BY day DESC;

-- name: Schedule :many
SELECT v.id,v.work_id,v.activity,v.status,v.starts,v.ends,o.name AS office,o.zone,w.number,
 string_agg(e.name,', ' ORDER BY e.name)::text AS crew
FROM visits v JOIN work w ON v.work_id=w.id JOIN sites s ON s.id=w.site_id
JOIN offices o ON o.id=s.office_id JOIN crew c ON c.visit_id=v.id JOIN employees e ON c.employee_id=e.id
WHERE (sqlc.arg(privileged)::boolean OR o.id=ANY(sqlc.arg(offices)::int[]))
AND v.status IN ('Planned','Confirmed')
GROUP BY v.id,o.id,w.id ORDER BY v.starts;

-- name: Availability :many
SELECT e.id,e.name,NOT EXISTS (
 SELECT FROM crew c JOIN visits busy ON busy.id=c.visit_id
 WHERE c.employee_id=e.id AND busy.status IN ('Planned','Confirmed')
 AND busy.starts<sqlc.arg(ends)::timestamptz AND busy.ends>sqlc.arg(starts)::timestamptz
) AS available
FROM employees e JOIN roles r ON e.role_id=r.id
WHERE e.active AND r.active AND (r.privileged OR EXISTS(
 SELECT FROM memberships m WHERE m.employee_id=e.id AND m.office_id=sqlc.arg(office)::int))
ORDER BY e.name;

-- name: MyTime :many
SELECT t.*,w.number FROM time_entries t JOIN work w ON t.work_id=w.id JOIN sites s ON s.id=w.site_id
WHERE t.employee_id=$1 AND (sqlc.arg(privileged)::boolean OR s.office_id=ANY(sqlc.arg(offices)::int[]))
ORDER BY t.day DESC,t.id DESC;

-- name: TimeHistory :many
SELECT a.details,a.occurred FROM audit a JOIN time_entries t ON t.id=a.record_id
WHERE a.action='record time' AND t.work_id=$1 AND (t.employee_id=$2 OR sqlc.arg(all_staff)::boolean)
ORDER BY a.id DESC;

-- name: Unassign :execrows
DELETE FROM assignments WHERE work_id=$1 AND employee_id=$2 AND responsibility=$3;

-- name: Leads :many
SELECT * FROM leads WHERE sqlc.arg(privileged)::boolean OR office_id=ANY(sqlc.arg(offices)::int[])
ORDER BY reminder,created DESC;

-- name: Followups :many
SELECT f.*,e.name FROM followups f JOIN leads l ON l.id=f.lead_id JOIN employees e ON e.id=f.employee_id
WHERE sqlc.arg(privileged)::boolean OR l.office_id=ANY(sqlc.arg(offices)::int[])
ORDER BY f.created DESC;

-- name: AddLead :exec
INSERT INTO leads(office_id,prospect,email,phone,source,service,property,parcel,estimate,notes,reminder)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11);

-- name: UpdateLead :one
UPDATE leads SET status=$1,reminder=$2,version=version+1
WHERE id=$3 AND version=$4 AND status<>'Converted' RETURNING office_id;

-- name: FollowUp :exec
INSERT INTO followups(lead_id,employee_id,note,status,reminder) VALUES($1,$2,$3,$4,$5);

-- name: ConvertLead :execrows
UPDATE leads SET status='Converted',version=version+1,work_id=$1,reminder=NULL
WHERE id=$2 AND office_id=$3 AND status='Qualified' AND version=$4;

-- name: ApplyEstimate :exec
UPDATE proposals p SET fee=l.estimate
FROM leads l WHERE p.work_id=$1 AND l.work_id=p.work_id AND l.estimate IS NOT NULL;

-- name: ReserveSubmission :execrows
INSERT INTO submissions(actor,operation,key) VALUES($1,$2,$3)
ON CONFLICT(actor,operation,key) DO UPDATE SET created=now()
WHERE submissions.created<=now()-interval '24 hours';

-- name: Clients :many
SELECT id,office_id,name,company FROM clients
WHERE sqlc.arg(privileged)::boolean OR office_id=ANY(sqlc.arg(offices)::int[])
ORDER BY name;

-- name: AddClient :one
INSERT INTO clients(office_id,name,company,billing) VALUES($1,$2,$3,$4) RETURNING id;

-- name: AddContact :exec
INSERT INTO contacts(client_id,name,email,phone,primary_contact,accounting,manager)
VALUES($1,$2,$3,$4,$5,$6,$7);

-- name: AddSite :one
INSERT INTO sites(office_id,client_id,name,service,owner,address,city,county,state,zip,township,parcel,tax_map,subdivision,lot,notes)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id;

-- The upsert serializes allocations for a calendar year, including change orders.
-- name: NextNumber :one
INSERT INTO annual_numbers(year,last_number) VALUES($1,1)
ON CONFLICT(year) DO UPDATE SET last_number=annual_numbers.last_number+1
RETURNING last_number;

-- name: CreateWork :one
INSERT INTO work(site_id,number,proposed,stage) VALUES($1,$2,$3,$4) RETURNING id;

-- name: CreateProposal :exec
INSERT INTO proposals(work_id) VALUES($1);

-- name: Projects :many
SELECT sqlc.embed(w),sqlc.embed(s),c.name AS client,coalesce(p.status,'')::text AS proposal_status
FROM work w JOIN sites s ON s.id=w.site_id JOIN clients c ON c.id=s.client_id
LEFT JOIN proposals p ON p.work_id=w.id AND p.change_number IS NULL
WHERE (sqlc.arg(privileged)::boolean OR s.office_id=ANY(sqlc.arg(offices)::int[]))
AND (w.stage='Proposal' AND sqlc.arg(proposals)::boolean OR w.stage<>'Proposal' AND sqlc.arg(projects)::boolean)
ORDER BY w.created DESC;

-- name: GetWork :one
SELECT sqlc.embed(w),s.office_id FROM work w JOIN sites s ON s.id=w.site_id
WHERE w.id=$1 FOR UPDATE OF w;

-- name: SetStage :execrows
UPDATE work SET stage=$1,previous=$2,version=version+1,
stage_since=CASE WHEN stage=$1 THEN stage_since ELSE now() END
WHERE id=$3 AND version=$4;

-- name: Proposal :one
SELECT * FROM proposals WHERE work_id=$1 AND id=$2;

-- name: SaveProposal :exec
UPDATE proposals SET status=$1,scope=$2,exclusions=$3,assumptions=$4,fee=$5,deposit=$6,
timeline=$7,notes=$8,decision_by=$9,decision_date=$10,evidence=$11,version=version+1 WHERE id=$12;

-- name: Proposals :many
SELECT * FROM proposals WHERE work_id=$1 ORDER BY id;

-- name: ChangeOrder :exec
INSERT INTO proposals(work_id,change_number) VALUES($1,$2);

-- name: ProposalHistory :many
SELECT details FROM audit WHERE action='proposal' AND record_id=$1 ORDER BY id DESC;

-- name: StageHistory :many
SELECT a.occurred,e.name,a.details FROM audit a JOIN employees e ON a.actor=e.id
WHERE action='stage' AND record_id=$1 ORDER BY a.id DESC;

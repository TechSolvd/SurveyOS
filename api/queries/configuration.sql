-- name: Authentication :one
SELECT * FROM authentication WHERE id;

-- name: SaveAuthentication :execrows
INSERT INTO authentication(issuer,client_id,callback,secret,session_hours)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT(id) DO UPDATE SET client_id=$2,callback=$3,secret=$4,session_hours=$5,version=authentication.version+1
WHERE authentication.issuer=$1 AND authentication.version=sqlc.arg(expected)::int;

-- name: RevokeAll :exec
DELETE FROM sessions;

-- name: Providers :many
SELECT id,endpoint,region,bucket,active,version FROM storage_providers ORDER BY id;

-- name: Provider :one
SELECT * FROM storage_providers WHERE id=$1;

-- name: CurrentProvider :one
SELECT * FROM storage_providers WHERE active;

-- name: AddProvider :one
INSERT INTO storage_providers(endpoint,bucket,credentials,region) VALUES($1,$2,$3,$4) RETURNING id;

-- name: RotateCredentials :execrows
UPDATE storage_providers SET credentials=$1,version=version+1 WHERE id=$2 AND version=$3;

-- name: DeactivateProvider :exec
UPDATE storage_providers SET active=false WHERE active;

-- name: ActivateProvider :execrows
UPDATE storage_providers SET active=true WHERE id=$1 AND version=$2;

-- name: Documents :many
SELECT * FROM documents WHERE work_id=$1 AND (category<>'Billing' OR sqlc.arg(billing)::boolean)
ORDER BY uploaded DESC;

-- name: Document :one
SELECT * FROM documents WHERE id=$1;

-- name: SaveDocument :one
INSERT INTO documents(work_id,category,name,version,provider_id,object_key,checksum,employee_id)
SELECT $1,$2,$3,coalesce(max(version),0)+1,$4,$5,$6,$7 FROM documents
WHERE work_id=$1 AND category=$2 AND name=$3 RETURNING id;

-- name: SourceDocuments :many
SELECT * FROM research_documents WHERE work_id=$1;

-- name: ProposalDocuments :many
SELECT * FROM proposal_documents WHERE work_id=$1;

-- name: LinkSource :execrows
INSERT INTO research_documents(work_id,source_id,document_id)
SELECT d.work_id,sqlc.arg(source_id)::int,d.id FROM documents d
WHERE d.work_id=$1 AND d.id=$2 AND category='Research';

-- name: LinkProposal :execrows
INSERT INTO proposal_documents(work_id,proposal_id,document_id)
SELECT d.work_id,sqlc.arg(proposal_id)::int,d.id FROM documents d
WHERE d.work_id=$1 AND d.id=$2 AND category='Proposal evidence';

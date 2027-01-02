-- name: Parcels :many
SELECT * FROM parcels WHERE work_id=$1 ORDER BY id;

-- name: AddParcel :exec
INSERT INTO parcels(work_id,relationship,identifier,parent_id,subdivision,lot,owner)
VALUES($1,$2,$3,$4,$5,$6,$7);

-- name: Sources :many
SELECT * FROM sources WHERE work_id=$1 ORDER BY id;

-- name: AddSource :exec
INSERT INTO sources(work_id,kind,reference,jurisdiction,recorded,book,page,instrument)
VALUES($1,$2,$3,$4,$5,$6,$7,$8);

-- name: Findings :many
SELECT * FROM findings WHERE work_id=$1 ORDER BY id DESC;

-- name: AddFinding :execrows
INSERT INTO findings(work_id,parcel_id,source_id,kind,grantor,grantee,note,checked,author)
SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9
WHERE $4<>'Transfer' OR EXISTS(SELECT FROM sources WHERE sources.id=$3 AND kind='Deed');

-- name: CheckFinding :execrows
UPDATE findings SET checked=$1 WHERE id=$2 AND work_id=$3 AND kind='Checklist' AND checked<>$1;

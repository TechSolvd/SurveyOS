-- name: ClientAccount :one
SELECT * FROM clients WHERE id=$1 FOR UPDATE;

-- name: Contacts :many
SELECT * FROM contacts WHERE client_id=$1 ORDER BY primary_contact DESC,name;

-- name: ProjectContacts :many
SELECT pc.* FROM project_contacts pc JOIN contacts c ON c.id=pc.contact_id
WHERE c.client_id=$1;

-- name: AttachContact :execrows
INSERT INTO project_contacts(work_id,contact_id)
SELECT w.id,c.id FROM work w JOIN sites s ON s.id=w.site_id
JOIN contacts c ON c.client_id=s.client_id WHERE w.id=$1 AND c.id=$2;

-- name: ClearPrimary :exec
UPDATE contacts SET primary_contact=false,version=version+1 WHERE client_id=$1 AND primary_contact AND id<>$2;

-- name: EditSite :execrows
UPDATE sites SET name=$1,service=$2,owner=$3,address=$4,city=$5,county=$6,state=$7,zip=$8,
township=$9,parcel=$10,tax_map=$11,subdivision=$12,lot=$13,notes=$14,version=version+1
WHERE id=$15 AND version=$16;

-- name: EditContact :execrows
UPDATE contacts SET name=$1,email=$2,phone=$3,primary_contact=$4,
accounting=$5,manager=$6,version=version+1 WHERE client_id=$7 AND id=$8 AND version=$9;

-- name: SaveClient :execrows
UPDATE clients SET name=$1,company=$2,billing=CASE WHEN sqlc.arg(edit_billing)::boolean THEN $3 ELSE billing END,
version=version+1 WHERE id=$4 AND version=$5;

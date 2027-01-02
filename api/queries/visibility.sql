-- name: CustomerUpdates :many
SELECT * FROM customer_updates WHERE work_id=$1 ORDER BY recorded DESC;

-- name: AddUpdate :one
INSERT INTO customer_updates(work_id,author,status,message,visible) VALUES($1,$2,$3,$4,$5) RETURNING id;

-- name: ShareUpdate :execrows
UPDATE customer_updates SET visible=$1 WHERE work_id=$2 AND id=$3 AND visible<>$1;

-- name: ShareVisit :execrows
UPDATE visits SET customer_visible=$1 WHERE work_id=$2 AND id=$3 AND customer_visible<>$1;

-- name: ShareDeliverable :execrows
UPDATE documents SET customer_visible=$1 WHERE work_id=$2 AND id=$3
 AND category='Deliverable' AND customer_visible<>$1;

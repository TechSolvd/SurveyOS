-- name: Invoices :many
SELECT i.*,coalesce(sum(p.amount) FILTER(WHERE p.reversed IS NULL),0)::bigint AS paid
FROM invoices i LEFT JOIN payments p ON p.invoice_id=i.id
WHERE i.work_id=$1 GROUP BY i.id ORDER BY i.id;

-- name: Payments :many
SELECT p.* FROM payments p JOIN invoices i ON i.id=p.invoice_id
WHERE i.work_id=$1 ORDER BY p.id;

-- name: AddInvoice :one
INSERT INTO invoices(work_id,number,amount,due) VALUES($1,$2,$3,$4) RETURNING id;

-- name: IssueInvoice :execrows
UPDATE invoices SET issued=now() WHERE id=$1 AND work_id=$2 AND issued IS NULL;

-- name: RecordPayment :one
INSERT INTO payments(invoice_id,amount,received_by)
SELECT i.id,sqlc.arg(cents)::bigint,sqlc.arg(actor)::int
FROM invoices i
WHERE i.id=$1 AND i.work_id=$2 AND i.issued IS NOT NULL
AND sqlc.arg(cents)::bigint <= i.amount-coalesce((SELECT sum(amount) FROM payments WHERE invoice_id=i.id AND reversed IS NULL),0)
RETURNING id;

-- name: ReversePayment :execrows
UPDATE payments SET reversed=now(),reversed_by=$1,reason=$2
WHERE payments.id=$3 AND reversed IS NULL AND invoice_id IN (SELECT id FROM invoices WHERE work_id=$4);

-- name: UnresolvedBilling :one
SELECT EXISTS(SELECT FROM invoices i WHERE work_id=$1 AND
 (issued IS NULL OR amount<>coalesce((SELECT sum(amount) FROM payments WHERE invoice_id=i.id AND reversed IS NULL),0)));

-- name: BillingProjects :many
SELECT w.id,w.number,s.name,w.stage FROM work w JOIN sites s ON w.site_id=s.id
WHERE w.stage<>'Proposal' AND (sqlc.arg(privileged)::boolean OR s.office_id=ANY(sqlc.arg(offices)::int[]))
ORDER BY w.created DESC;

-- name: CreateInvoice :one
INSERT INTO invoices (project, number, amount, due, notes, issued)
VALUES (@project::integer,
    @number::text, @amount::text::numeric, @due::text::date, @notes::text,
    sqlc.narg(issued)::text::date)
RETURNING id;

-- name: UpdateInvoice :one
UPDATE invoices
SET number = @number::text, amount = @amount::text::numeric, due = @due::text::date, notes = @notes::text, issued = sqlc.narg(issued)::text::date, revision = revision + 1
WHERE id = @id::integer AND project = @project::integer AND issued IS NULL AND revision = @revision::integer
RETURNING id;

-- name: RecordPayment :one
INSERT INTO payments (invoice, amount, paid, reference, actor)
SELECT id, @amount::text::numeric, @paid::text::date, @reference::text, @actor::integer
FROM balances
WHERE id = @invoice::integer AND project = @project::integer AND issued IS NOT NULL AND
    outstanding>=@amount::text::numeric
RETURNING id;

-- name: ReversePayment :one
INSERT INTO reversals (payment, reason, actor)
SELECT p.id, @reason::text, @actor::integer
FROM payments p
    JOIN invoices i ON i.id = p.invoice
WHERE p.id = @payment::integer AND i.project = @project::integer
RETURNING payment;

-- name: ListBilling :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT p.id, p.number, s.name, c.name customer,
    (SELECT json_agg(i
    ORDER BY i.due)
    FROM (
    SELECT b.id, b.number, b.amount::text, b.notes, b.revision, b.issued, b.due, b.received::text,
        b.outstanding::text,
    b.issued IS NOT NULL AND b.outstanding>0 AND b.due<(now() AT TIME ZONE o.zone)::date overdue,
    (SELECT json_agg(json_build_object('id', a.id, 'paid', a.paid, 'amount', a.amount::text,
        'reference', a.reference, 'reason', r.reason))
    FROM payments a
        LEFT JOIN reversals r ON r.payment = a.id
    WHERE a.invoice = b.id) payments
    FROM balances b
    WHERE b.project = p.id)i) invoices
    FROM projects p
        JOIN clients c ON c.id = p.client
        JOIN sites s ON s.id = p.site
        JOIN offices o ON o.id = c.office
    WHERE p.started IS NOT NULL AND (@admin::boolean OR c.office = ANY(@offices::int[]))
    ORDER BY p.id DESC
) AS item;

-- name: Performance :one
WITH work AS(SELECT p.*
FROM projects p
    JOIN clients c ON c.id = p.client
WHERE @admin::boolean OR c.office = ANY(@offices::int[])),
quotes AS(SELECT a.status, t.fee
FROM proposals a
    JOIN work w ON w.id = a.project
    JOIN LATERAL(SELECT fee
FROM terms
WHERE proposal = a.id
ORDER BY revision DESC LIMIT 1)t ON TRUE),
sales AS(SELECT b.*
FROM balances b
    JOIN work w ON w.id = b.project
WHERE b.issued IS NOT NULL)
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT (SELECT count(*)
    FROM work
    WHERE started IS NOT NULL AND closed IS NULL) active,
    (SELECT coalesce(sum(collected), 0)
    FROM work) points,
    (SELECT coalesce(sum(fee), 0)::text
    FROM quotes
    WHERE status IN ('Draft', 'Sent')) pipeline,
    (SELECT coalesce(sum(fee), 0)::text
    FROM quotes
    WHERE status = 'Accepted') accepted,
    coalesce(sum(amount), 0)::text invoiced, coalesce(sum(received), 0)::text received,
        coalesce(sum(outstanding), 0)::text outstanding,
    (SELECT coalesce(sum(hours), 0)
    FROM current_effort
    WHERE project IN(SELECT id
    FROM work)) effort
    FROM sales
) AS item;

-- name: CreateChangeOrder :one
INSERT INTO proposals (project, number, change_order)
VALUES (@project::integer,
    'P-'||next_number((now() AT TIME ZONE @zone::text)::date), TRUE)
RETURNING id, revision;

-- name: ReviseProposal :one
UPDATE proposals
SET revision = revision + 1, status = 'Draft'
WHERE id = @id::integer AND project = @project::integer AND revision = @revision::integer AND status
    IN ('Draft', 'Sent')
RETURNING revision;

-- name: AddTerms :exec
INSERT INTO terms (proposal, revision, scope, exclusions, assumptions, fee, deposit, timeline,
    notes, actor)
VALUES (@id::integer, @revision::integer, @scope::text, @exclusions::text, @assumptions::text,
    @fee::text::numeric, @deposit::text, @timeline::text, @notes::text, @actor::integer);

-- name: SetProposalStatus :one
UPDATE proposals
SET status = @status::text, revision = revision + 1
WHERE id = @id::integer AND project = @project::integer AND revision = @revision::integer
    AND status IN ('Draft', 'Sent') AND @status::text IN ('Sent', 'Accepted', 'Rejected')
    AND EXISTS (SELECT 1 FROM terms
WHERE proposal = @id::integer)
RETURNING change_order;

-- name: RecordDecision :exec
INSERT INTO decisions (proposal, maker, decided, evidence, actor)
VALUES (@id::integer, @maker::text,
    @decided::text::date, @evidence::text, @actor::integer);

-- name: ActivateProposal :exec
UPDATE projects
SET stage = CASE WHEN @accepted::boolean THEN 'Research' ELSE 'Rejected' END,
started = CASE WHEN @accepted::boolean THEN now() END, entered = now(), revision = revision + 1
WHERE id = @project::integer;

-- name: ListProposals :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT a.*, d.maker, d.decided, d.evidence,
    (SELECT json_agg(t
    ORDER BY revision DESC)
    FROM (SELECT *, fee::text amount
    FROM terms
    WHERE proposal = a.id)t) versions
    FROM proposals a
        LEFT JOIN decisions d ON d.proposal = a.id
    WHERE project = @project::integer
    ORDER BY id
) AS item;

-- name: ListHistory :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT h.*, e.name
    FROM history h
        JOIN employees e ON e.id = h.actor
    WHERE project = @project::integer
    ORDER BY h.id DESC
) AS item;

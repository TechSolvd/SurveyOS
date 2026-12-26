-- name: DeactivateStorage :exec
UPDATE storage
SET active = FALSE
WHERE active;

-- name: CreateStorage :one
INSERT INTO storage (endpoint, bucket, region, credentials, active)
VALUES (@endpoint::text,
    @bucket::text, @region::text, @encrypted::bytea, @active::boolean)
RETURNING id;

-- name: UpdateStorage :one
UPDATE storage
SET credentials = @encrypted::bytea, active = active OR @active::boolean, revision = revision + 1
WHERE id = @id::integer AND endpoint = @endpoint::text AND bucket = @bucket::text AND revision = @revision::integer
RETURNING id;

-- name: GetStorage :one
SELECT id, endpoint, bucket, region, credentials
FROM storage
WHERE (@id::integer = 0 AND active) OR id = @id::integer;

-- name: RecentUpload :one
SELECT coalesce((SELECT id
FROM documents
WHERE project = @project::integer AND category = @category::text AND name = @name::text AND checksum
    = @checksum::bytea
    AND created>now()-INTERVAL '24 hours'
ORDER BY id DESC LIMIT 1), 0)::int AS existing;

-- name: AddDocument :one
INSERT INTO documents (project, category, name, version, storage, object_key, checksum, actor,
    source, proposal, visible)
SELECT @project::integer, @category::text, @name::text, coalesce(max(version), 0)+1,
    @provider::integer, @key::text, @checksum::bytea, @actor::integer, nullif(@source::integer, 0),
    nullif(@proposal::integer, 0), @visible::boolean
FROM documents
WHERE project = @project::integer AND category = @category::text AND name = @name::text
RETURNING id;

-- name: VerifyDocument :exec
UPDATE documents
SET verified = TRUE
WHERE id = @id::integer;

-- name: GetDocument :one
SELECT category, name, storage, object_key, verified, checksum
FROM documents
WHERE project = @project::integer AND id = @id::integer;

-- name: ListStorage :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT id, endpoint, bucket, region, active, revision
    FROM storage
) AS item;

-- name: ListDocuments :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT id, name, category, version, verified, created, source, proposal, visible
    FROM documents
    WHERE project = @project::integer AND
    (CASE WHEN category = 'Billing' THEN @billing::boolean ELSE @operations::boolean END)
    ORDER BY id DESC
) AS item;

-- name: Audit :exec
INSERT INTO audit (actor, action, details)
VALUES (@actor::integer, @action::text, @details::jsonb);

-- name: ExpireRetry :exec
DELETE FROM retries
WHERE actor = @actor::integer AND key = @key::text::uuid AND expires<=now();

-- name: ClaimRetry :execrows
INSERT INTO retries (actor, key, signature, expires, result)
VALUES (@actor::integer,
    @key::text::uuid, @sig::bytea, now()+INTERVAL '24 hours', 'null')
ON CONFLICT DO NOTHING;

-- name: GetReceipt :one
SELECT result::int
FROM retries
WHERE actor = @actor::integer AND key = @key::text::uuid AND signature = @sig::bytea;

-- name: SaveReceipt :exec
UPDATE retries
SET result = to_jsonb(@id::integer)
WHERE actor = @actor::integer AND key = @key::text::uuid;

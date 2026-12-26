-- name: EffectiveAccess :one
SELECT e.id, e.name, r.privileged,
array(SELECT code
FROM grants
WHERE role_id = r.id)::text[] AS permissions,
array(SELECT office
FROM memberships
WHERE employee = e.id)::int[] AS offices
FROM sessions s
    JOIN employees e ON e.id = s.employee
    JOIN roles r ON r.id = e.role_id
WHERE digest = $1 AND expires>now() AND e.active AND r.active;

-- name: MayManageRole :one
SELECT NOT EXISTS (
SELECT t.code
FROM grants t
WHERE t.role_id = @target
except
SELECT g.code
FROM grants g
    JOIN employees e ON e.role_id = g.role_id
WHERE e.id = @actor
) AS allowed;

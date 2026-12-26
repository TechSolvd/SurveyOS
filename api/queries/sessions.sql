-- name: Logout :exec
DELETE FROM sessions
WHERE employee = @actor::integer;

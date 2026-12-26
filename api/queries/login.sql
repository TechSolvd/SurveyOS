-- name: ConfigureIdentity :exec
INSERT INTO identity_config (issuer, client, secret)
VALUES (@issuer::text, @client::text,
    @secret::bytea);

-- name: BootstrapAdministrator :one
INSERT INTO employees (name, initials, title, email, role_id, subject)
SELECT 'Administrator', 'IT', 'IT', '', id, @subject::text
FROM roles
WHERE privileged AND NOT EXISTS (SELECT 1 FROM employees)
RETURNING id;

-- name: GetIdentity :one
SELECT issuer, client, secret
FROM identity_config;

-- name: CreateSession :execrows
INSERT INTO sessions SELECT @digest::bytea, e.id, now()+INTERVAL '8 hours'
FROM employees e
    JOIN roles r ON r.id = e.role_id CROSS JOIN identity_config i
WHERE subject = @subject::text AND e.active AND r.active AND issuer = @issuer::text AND client = @client::text;

-- name: ClientOffice :one
SELECT office
FROM clients
WHERE id = @client::integer;

-- name: CreateClient :one
INSERT INTO clients (office, kind, name, email, phone, billing)
VALUES (@office::integer,
    @kind::text, @name::text, @email::text, @phone::text, @billing::text)
RETURNING id;

-- name: UpdateClient :one
UPDATE clients
SET kind = @kind::text, name = @name::text, email = @email::text, phone = @phone::text, billing = @billing::text, revision = revision + 1
WHERE id = @id::integer AND revision = @revision::integer AND office = @office::integer
RETURNING id;

-- name: ResetPrimary :exec
UPDATE contacts
SET primary_contact = FALSE
WHERE client = @client::integer;

-- name: CreateContact :one
INSERT INTO contacts (client, name, email, phone, primary_contact, manager, accounting,
    company_access, billing_access)
VALUES (@client::integer, @name::text, @email::text, @phone::text, @primary::boolean,
    @manager::boolean, @accounting::boolean, @company_access::boolean, @billing_access::boolean)
RETURNING id;

-- name: CreateSite :one
INSERT INTO sites (client, name, service, owner, address, city, county, state, zip, township,
    parcel, tax_map, subdivision, lot, notes)
VALUES (@client::integer, @name::text, @service::text, @owner::text, @address::text, @city::text,
    @county::text, @state::text, @zip::text, @township::text, @parcel::text, @tax_map::text,
    @subdivision::text, @lot::text, @notes::text)
RETURNING id;

-- name: UpdateSite :one
UPDATE sites
SET name = @name::text, service = @service::text, owner = @owner::text, address = @address::text,
    city = @city::text, county = @county::text, state = @state::text, zip = @zip::text, township = @township::text,
parcel = @parcel::text, tax_map = @tax_map::text, subdivision = @subdivision::text, lot = @lot::text, notes = @notes::text, revision = revision + 1
WHERE client = @client::integer AND id = @id::integer AND revision = @revision::integer
RETURNING id;

-- name: UpdateLead :one
UPDATE leads l
SET status = @status::text, reminder = sqlc.narg(reminder)::text::date, revision = l.revision + 1
FROM sites s
    JOIN clients c ON c.id = s.client
WHERE l.site = s.id AND l.id = @id::integer AND l.revision = @revision::integer AND
    l.status<>'Converted' AND @status::text<>'Converted'
    AND (@admin::boolean OR c.office = ANY(@offices::int[]))
RETURNING l.id;

-- name: AddFollowup :exec
INSERT INTO followups (lead, actor, notes, status)
VALUES (@id::integer, @actor::integer,
    @notes::text, @status::text);

-- name: LockSite :one
SELECT client
FROM sites
WHERE id = @site::integer FOR UPDATE;

-- name: CreateLead :one
INSERT INTO leads (site, source, fee, reminder)
VALUES (@site::integer, @source::text,
    sqlc.narg(fee)::text::numeric, sqlc.narg(reminder)::text::date)
RETURNING id;

-- name: CanConvert :one
SELECT (NOT EXISTS (SELECT 1 FROM leads
WHERE site = @site::integer AND status NOT IN ('Qualified', 'Converted')))::boolean AS eligible;

-- name: ConvertLead :exec
UPDATE leads
SET status = 'Converted', revision = revision + 1, reminder = NULL
WHERE site = @site::integer AND status = 'Qualified';

-- name: CreateProject :one
INSERT INTO projects (site, client, number, stage, started)
SELECT @site::integer, @client::integer, next_number((now() AT TIME ZONE zone)::date),
CASE WHEN @proposed::boolean THEN 'Proposed' ELSE 'Research' END, CASE WHEN NOT @proposed::boolean
    THEN now() END
FROM offices
WHERE id = @office::integer
RETURNING id;

-- name: CreateProposal :exec
INSERT INTO proposals (project, number, change_order) SELECT id, 'P-'||number, FALSE
FROM projects
WHERE id = @id::integer;

-- name: ListClients :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT *
    FROM clients
    WHERE @admin::boolean OR office = ANY(@offices::int[])
    ORDER BY name
) AS item;

-- name: ListContacts :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT t.*
    FROM contacts t
        JOIN clients c ON t.client = c.id
    WHERE @admin::boolean OR office = ANY(@offices::int[])
) AS item;

-- name: ListSites :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT s.*, l.id lead, l.status, l.reminder, l.source, l.fee::text, l.revision lead_revision,
    (SELECT json_agg(f
    ORDER BY at DESC)
    FROM followups f
    WHERE lead = l.id) followups
    FROM sites s
        JOIN clients c ON s.client = c.id
        LEFT JOIN leads l ON l.site = s.id
    WHERE @admin::boolean OR office = ANY(@offices::int[])
    ORDER BY s.id DESC
) AS item;

-- name: CreateParcel :one
INSERT INTO parcels (project, kind, identifier, owner, subdivision, lot, parent, adjoins)
VALUES (@project::integer, @kind::text, @identifier::text, @owner::text, @subdivision::text,
    @lot::text, sqlc.narg(parent)::integer, sqlc.narg(adjoins)::integer)
RETURNING id;

-- name: CreateSource :one
INSERT INTO sources (project, kind, name, recorded, jurisdiction, book, page, instrument)
VALUES (@project::integer, @kind::text, @name::text, sqlc.narg(recorded)::text::date,
    @jurisdiction::text, @book::text, @page::text, @instrument::text)
RETURNING id;

-- name: CreateFinding :one
INSERT INTO findings (project, parcel, kind, grantor, grantee, body, done, deed, actor)
VALUES (@project::integer, @parcel::integer, @kind::text, @grantor::text, @grantee::text,
    @body::text, @done::boolean, sqlc.narg(deed)::integer, @actor::integer)
RETURNING id;

-- name: CiteSources :exec
INSERT INTO citations SELECT @id::integer, unnest(@sources::int[]), @project::integer;

-- name: CreateProduction :one
INSERT INTO production (project, kind, label, notes, parcel, source, northing, easting, elevation,
    system, horizontal, vertical, units, geoid, scale, bearing,
area, plan, homeowner, deliverable, ordered, completed, actor, corrects)
VALUES (@project::integer, @kind::text, @label::text, @notes::text, sqlc.narg(parcel)::integer,
    sqlc.narg(source)::integer, sqlc.narg(northing)::text::numeric,
    sqlc.narg(easting)::text::numeric, sqlc.narg(elevation)::text::numeric, @system::text,
    @horizontal::text, @vertical::text, @units::text, @geoid::text, sqlc.narg(scale)::text::numeric,
    @bearing::text, sqlc.narg(area)::text::numeric, @plan::text, @homeowner::text,
    @deliverable::text, sqlc.narg(ordered)::text::date, sqlc.narg(completed)::text::date,
    @actor::integer, sqlc.narg(corrects)::integer)
RETURNING id;

-- name: GetResearch :one
SELECT coalesce(json_agg(item), '[]')::json AS items
FROM (
    SELECT
    (SELECT json_agg(a)
    FROM parcels a
    WHERE project = @project::integer) parcels,
    (SELECT json_agg(s)
    FROM sources s
    WHERE project = @project::integer) sources,
    (SELECT json_agg(v)
    FROM (SELECT f.*, array(SELECT source
    FROM citations
    WHERE finding = f.id) sources
    FROM findings f
    WHERE project = @project::integer)v) findings,
    (SELECT json_agg(v)
    FROM (SELECT a.*, b.id replaced
    FROM production a
        LEFT JOIN production b ON b.corrects = a.id
    WHERE a.project = @project::integer)v) production,
    (SELECT json_agg(v)
    FROM (SELECT units, sum(area)::text total
    FROM production a
    WHERE a.project = @project::integer AND kind = 'Impervious surface'
        AND NOT EXISTS(SELECT
    FROM production
    WHERE corrects = a.id) GROUP BY units)v) areas
) AS item;

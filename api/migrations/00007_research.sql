-- +goose Up
CREATE TABLE parcels (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    relationship text NOT NULL CHECK(relationship IN ('Subject','Parent','Adjoining')),
    identifier text NOT NULL CHECK(btrim(identifier)<>''),
    parent_id integer,
    subdivision text NOT NULL,
    lot text NOT NULL,
    owner text NOT NULL,
    UNIQUE(work_id,id),
    UNIQUE(work_id,identifier),
    FOREIGN KEY(work_id,parent_id) REFERENCES parcels(work_id,id)
);
CREATE TABLE sources (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    kind text NOT NULL,
    reference text NOT NULL CHECK(btrim(reference)<>''),
    jurisdiction text NOT NULL,
    recorded date,
    book text NOT NULL,
    page text NOT NULL,
    instrument text NOT NULL,
    UNIQUE(work_id,id)
);
CREATE TABLE findings (
    id serial PRIMARY KEY,
    work_id integer NOT NULL,
    parcel_id integer NOT NULL,
    source_id integer,
    kind text NOT NULL CHECK(kind IN ('Transfer','Plat','Easement','Right-of-way','Zoning','Setback','FEMA','Note','Checklist')),
    grantor text NOT NULL,
    grantee text NOT NULL,
    note text NOT NULL,
    checked boolean NOT NULL,
    author integer NOT NULL REFERENCES employees,
    created timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY(work_id,parcel_id) REFERENCES parcels(work_id,id),
    FOREIGN KEY(work_id,source_id) REFERENCES sources(work_id,id)
);
-- +goose Down
DROP TABLE findings,sources,parcels;

-- +goose Up
CREATE TABLE authentication (
    id boolean PRIMARY KEY DEFAULT true CHECK(id),
    issuer text NOT NULL,
    client_id text NOT NULL,
    callback text NOT NULL,
    secret bytea NOT NULL,
    session_hours integer NOT NULL CHECK(session_hours>0),
    version integer NOT NULL DEFAULT 1
);
CREATE TABLE storage_providers (
    id serial PRIMARY KEY,
    endpoint text NOT NULL,
    region text NOT NULL DEFAULT '',
    bucket text NOT NULL,
    credentials bytea NOT NULL,
    active boolean NOT NULL DEFAULT false,
    version integer NOT NULL DEFAULT 1,
    UNIQUE(endpoint,bucket)
);
CREATE UNIQUE INDEX active_provider ON storage_providers(active) WHERE active;
CREATE TABLE documents (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    category text NOT NULL CHECK(category IN ('Research','Project','Proposal evidence','Billing','Deliverable')),
    name text NOT NULL,
    version integer NOT NULL,
    provider_id integer NOT NULL REFERENCES storage_providers,
    object_key text NOT NULL UNIQUE,
    checksum bytea NOT NULL,
    uploaded timestamptz NOT NULL DEFAULT now(),
    employee_id integer NOT NULL REFERENCES employees,
    customer_visible boolean NOT NULL DEFAULT false,
    UNIQUE(work_id,category,name,version),
    CHECK(NOT customer_visible OR (category='Deliverable'))
);
-- +goose Down
DROP TABLE documents,storage_providers,authentication;

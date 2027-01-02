-- +goose Up
CREATE TABLE clients (
    version integer NOT NULL DEFAULT 1,
    id serial PRIMARY KEY,
    office_id integer NOT NULL REFERENCES offices,
    name text NOT NULL CHECK(btrim(name)<>''),
    company boolean NOT NULL,
    billing text NOT NULL,
    UNIQUE(id,office_id)
);
CREATE TABLE contacts (
    version integer NOT NULL DEFAULT 1,
    id serial PRIMARY KEY,
    client_id integer NOT NULL REFERENCES clients,
    name text NOT NULL,
    email text NOT NULL,
    phone text NOT NULL,
    primary_contact boolean NOT NULL,
    accounting boolean NOT NULL,
    manager boolean NOT NULL,
    UNIQUE(client_id,name,email,phone)
);
CREATE UNIQUE INDEX primary_contact ON contacts(client_id) WHERE primary_contact;
CREATE TABLE sites (
    id serial PRIMARY KEY,
    office_id integer NOT NULL REFERENCES offices,
    client_id integer NOT NULL,
    name text NOT NULL CHECK (btrim(name)<>''),
    service text NOT NULL CHECK (btrim(service)<>''),
    owner text NOT NULL,
    address text NOT NULL,
    city text NOT NULL,
    county text NOT NULL,
    state text NOT NULL,
    zip text NOT NULL,
    township text NOT NULL,
    parcel text NOT NULL,
    tax_map text NOT NULL,
    subdivision text NOT NULL,
    lot text NOT NULL,
    notes text NOT NULL,
    CHECK (btrim(address)<>'' OR btrim(parcel)<>''),
    FOREIGN KEY(client_id,office_id) REFERENCES clients(id,office_id)
);
CREATE TABLE annual_numbers (
    year integer PRIMARY KEY,
    last_number integer NOT NULL CHECK(last_number BETWEEN 1 AND 9999)
);
CREATE TABLE work (
    id serial PRIMARY KEY,
    site_id integer NOT NULL REFERENCES sites,
    number text NOT NULL UNIQUE,
    proposed boolean NOT NULL,
    stage text NOT NULL CHECK(stage IN ('Proposal','Research','Fieldwork','Drafting','Review','Rework','Delivery','Completed','Cancelled','Hold','Archived')),
    previous text NOT NULL DEFAULT '',
    created timestamptz NOT NULL DEFAULT now(),
    stage_since timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1
);
CREATE TABLE proposals (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    change_number text UNIQUE,
    version integer NOT NULL DEFAULT 1,
    status text NOT NULL DEFAULT 'Draft' CHECK(status IN ('Draft','Sent','Accepted','Rejected')),
    scope text NOT NULL DEFAULT '',
    exclusions text NOT NULL DEFAULT '',
    assumptions text NOT NULL DEFAULT '',
    fee bigint NOT NULL DEFAULT 0 CHECK(fee>=0),
    deposit text NOT NULL DEFAULT '',
    timeline text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    decision_by text NOT NULL DEFAULT '',
    decision_date date,
    evidence text NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX original_proposal ON proposals(work_id) WHERE change_number IS NULL;
CREATE TABLE submissions (
    actor integer REFERENCES employees,
    operation text,
    key text,
    created timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(actor,operation,key)
);
-- +goose Down
DROP TABLE submissions,proposals,work,annual_numbers,sites,contacts,clients;

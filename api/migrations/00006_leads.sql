-- +goose Up
CREATE TABLE leads (
    id serial PRIMARY KEY,
    office_id integer NOT NULL REFERENCES offices,
    prospect text NOT NULL CHECK(btrim(prospect)<>''),
    email text NOT NULL,
    phone text NOT NULL,
    source text NOT NULL,
    service text NOT NULL,
    property text NOT NULL,
    parcel text NOT NULL,
    estimate bigint CHECK(estimate>=0),
    notes text NOT NULL,
    reminder date,
    status text NOT NULL DEFAULT 'Inquiry' CHECK(status IN ('Inquiry','Qualified','Lost','Archived','Converted')),
    work_id integer UNIQUE REFERENCES work,
    version integer NOT NULL DEFAULT 1,
    created timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE followups (
    id serial PRIMARY KEY,
    lead_id integer NOT NULL REFERENCES leads,
    employee_id integer NOT NULL REFERENCES employees,
    note text NOT NULL,
    status text NOT NULL,
    reminder date,
    created timestamptz NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE followups,leads;

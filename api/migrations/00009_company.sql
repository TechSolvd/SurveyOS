-- +goose Up
CREATE TABLE company (
    id boolean PRIMARY KEY DEFAULT true CHECK(id),
    name text NOT NULL CHECK(btrim(name)<>''),
    business text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    phone text NOT NULL DEFAULT '',
    address text NOT NULL DEFAULT '',
    version integer NOT NULL DEFAULT 1
);
INSERT INTO company(name) VALUES('GeoNexa');
CREATE TABLE hr_records (
    id serial PRIMARY KEY,
    employee_id integer NOT NULL REFERENCES employees,
    author integer NOT NULL REFERENCES employees,
    recorded timestamptz NOT NULL DEFAULT now(),
    note text NOT NULL CHECK(btrim(note)<>'')
);
CREATE TABLE project_contacts (
    work_id integer REFERENCES work,
    contact_id integer REFERENCES contacts,
    PRIMARY KEY(work_id,contact_id)
);
ALTER TABLE offices ADD COLUMN version integer NOT NULL DEFAULT 1;
ALTER TABLE sites ADD COLUMN version integer NOT NULL DEFAULT 1;
-- +goose Down
ALTER TABLE sites DROP COLUMN version;
ALTER TABLE offices DROP COLUMN version;
DROP TABLE project_contacts,hr_records,company;

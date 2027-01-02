-- +goose Up
CREATE TABLE customer_updates (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    author integer NOT NULL REFERENCES employees,
    status text NOT NULL CHECK(btrim(status)<>''),
    message text NOT NULL,
    visible boolean NOT NULL DEFAULT false,
    recorded timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE client_access (
    contact_id integer PRIMARY KEY REFERENCES contacts,
    company_wide boolean NOT NULL DEFAULT false,
    accounting boolean NOT NULL DEFAULT false
);
ALTER TABLE project_contacts ADD COLUMN customer_access boolean NOT NULL DEFAULT false;
ALTER TABLE visits ADD COLUMN customer_visible boolean NOT NULL DEFAULT false;
-- +goose Down
ALTER TABLE visits DROP COLUMN customer_visible;
ALTER TABLE project_contacts DROP COLUMN customer_access;
DROP TABLE client_access,customer_updates;

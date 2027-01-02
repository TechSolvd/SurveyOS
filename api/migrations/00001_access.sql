-- +goose Up
CREATE TABLE roles (
    id serial PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    active boolean NOT NULL DEFAULT true,
    privileged boolean NOT NULL DEFAULT false,
    version integer NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX one_privileged_role ON roles(privileged) WHERE privileged;

CREATE TABLE permissions (name text PRIMARY KEY);
CREATE TABLE role_permissions (
    role_id integer REFERENCES roles,
    permission text REFERENCES permissions,
    PRIMARY KEY (role_id, permission)
);
INSERT INTO roles(name, privileged) VALUES ('SuperUser',true),('Company Admin',false),('Employee',false);
INSERT INTO permissions VALUES ('company'),('employees'),('hr'),('accounting'),('invoicing'),
    ('payments'),('performance'),('clients'),('leads'),('proposals'),('projects'),
    ('research'),('production'),('scheduling'),('time'),('documents');
INSERT INTO role_permissions
SELECT r.id,p.name FROM roles r CROSS JOIN permissions p
WHERE r.name <> 'Employee' OR p.name IN
    ('clients','leads','proposals','projects','research','production','scheduling','time','documents');

CREATE TABLE offices (
    id serial PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    zone text NOT NULL,
    address text NOT NULL DEFAULT ''
);
CREATE TABLE employees (
    id serial PRIMARY KEY,
    subject text NOT NULL UNIQUE CHECK (btrim(subject) <> ''),
    name text NOT NULL CHECK (btrim(name) <> ''),
    initials text NOT NULL,
    title text NOT NULL CHECK (title IN ('IT','Office Admin','Researcher','Survey Technician','CAD Technician','PLS')),
    email text NOT NULL,
    phone text NOT NULL DEFAULT '',
    role_id integer NOT NULL REFERENCES roles,
    active boolean NOT NULL DEFAULT true,
    version integer NOT NULL DEFAULT 1
);
CREATE TABLE memberships (
    employee_id integer REFERENCES employees,
    office_id integer REFERENCES offices,
    PRIMARY KEY(employee_id,office_id)
);
CREATE TABLE sessions (
    digest bytea PRIMARY KEY,
    employee_id integer NOT NULL REFERENCES employees,
    expires timestamptz NOT NULL
);
CREATE INDEX employee_sessions ON sessions(employee_id);
CREATE TABLE audit (
    id bigserial PRIMARY KEY,
    occurred timestamptz NOT NULL DEFAULT now(),
    actor integer NOT NULL REFERENCES employees,
    action text NOT NULL,
    record_id integer NOT NULL,
    details jsonb NOT NULL
);

-- +goose Down
DROP TABLE audit,sessions,memberships,employees,offices,role_permissions,permissions,roles;

-- +goose Up
CREATE TABLE assignments (
    work_id integer REFERENCES work,
    employee_id integer REFERENCES employees,
    responsibility text CHECK(responsibility IN ('Project manager','Researcher','Field crew','Drafter','Checker')),
    PRIMARY KEY(work_id,employee_id,responsibility)
);
CREATE TABLE tasks (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    employee_id integer NOT NULL REFERENCES employees,
    description text NOT NULL CHECK(btrim(description)<>''),
    due date NOT NULL,
    status text NOT NULL DEFAULT 'Open' CHECK(status IN ('Open','Complete','Cancelled'))
);
CREATE INDEX work_tasks ON tasks(work_id);
CREATE TABLE visits (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    activity text NOT NULL CHECK(btrim(activity)<>''),
    starts timestamptz NOT NULL,
    ends timestamptz NOT NULL CHECK(ends>starts),
    status text NOT NULL DEFAULT 'Planned' CHECK(status IN ('Planned','Confirmed','Complete','Cancelled'))
);
CREATE INDEX work_visits ON visits(work_id);
CREATE TABLE crew (
    employee_id integer REFERENCES employees,
    visit_id integer REFERENCES visits,
    PRIMARY KEY(employee_id,visit_id)
);
CREATE TABLE time_entries (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    employee_id integer NOT NULL REFERENCES employees,
    day date NOT NULL,
    activity text NOT NULL CHECK(activity IN ('Research','Travel','Fieldwork','Drafting','Review','Administration')),
    minutes integer NOT NULL CHECK(minutes BETWEEN 1 AND 1440),
    billable boolean NOT NULL,
    version integer NOT NULL DEFAULT 1
);
CREATE INDEX work_time ON time_entries(work_id,employee_id);

-- +goose Down
DROP TABLE time_entries,crew,visits,tasks,assignments;

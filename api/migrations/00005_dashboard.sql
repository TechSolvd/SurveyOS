-- +goose Up
CREATE TABLE recent_projects (
    employee_id integer REFERENCES employees,
    work_id integer REFERENCES work,
    viewed timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY(employee_id,work_id)
);
CREATE TABLE progress (
    work_id integer PRIMARY KEY REFERENCES work,
    estimated_minutes integer CHECK(estimated_minutes>=0),
    estimated_points integer CHECK(estimated_points>=0),
    collected_points integer CHECK(collected_points>=0),
    start_date date,
    completion_date date,
    target_date date,
    version integer NOT NULL DEFAULT 1
);
-- +goose Down
DROP TABLE progress,recent_projects;

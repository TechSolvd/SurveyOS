-- +goose Up
CREATE TABLE survey_settings (
    work_id integer PRIMARY KEY REFERENCES work,
    title_block text NOT NULL,
    coordinate_system text NOT NULL,
    horizontal_datum text NOT NULL,
    vertical_datum text NOT NULL,
    units text NOT NULL,
    geoid text NOT NULL,
    scale_factor text NOT NULL,
    bearing_basis text NOT NULL,
    version integer NOT NULL DEFAULT 1
);
CREATE TABLE control_points (
    version integer NOT NULL DEFAULT 1,
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    label text NOT NULL CHECK(btrim(label)<>''),
    benchmark boolean NOT NULL,
    ngs text NOT NULL,
    northing text NOT NULL,
    easting text NOT NULL,
    elevation text NOT NULL,
    notes text NOT NULL,
    UNIQUE(work_id,label)
);
CREATE TABLE lots (
    version integer NOT NULL DEFAULT 1,
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    number text NOT NULL CHECK(btrim(number)<>''),
    house_plan text NOT NULL,
    homeowner text NOT NULL,
    UNIQUE(work_id,number)
);
CREATE TABLE lot_deliverables (
    id serial PRIMARY KEY,
    lot_id integer NOT NULL REFERENCES lots,
    name text NOT NULL CHECK(btrim(name)<>''),
    ordered date NOT NULL,
    completed date CHECK(completed>=ordered)
);
CREATE TABLE plat_items (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    kind text NOT NULL CHECK(kind IN ('Plat','Survey note','Legend','Impervious surface','Review')),
    label text NOT NULL CHECK(btrim(label)<>''),
    details text NOT NULL,
    source_id integer,
    area numeric CHECK(area>=0),
    author integer NOT NULL REFERENCES employees,
    created timestamptz NOT NULL DEFAULT now(),
    version integer NOT NULL DEFAULT 1,
    FOREIGN KEY(work_id,source_id) REFERENCES sources(work_id,id),
    CHECK(area IS NULL OR kind='Impervious surface')
);
-- +goose Down
DROP TABLE plat_items,lot_deliverables,lots,control_points,survey_settings;

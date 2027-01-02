-- +goose Up
CREATE TABLE invoices (
    id serial PRIMARY KEY,
    work_id integer NOT NULL REFERENCES work,
    number text NOT NULL UNIQUE CHECK (btrim(number)<>''),
    amount bigint NOT NULL CHECK (amount BETWEEN 1 AND 9007199254740991),
    due date NOT NULL,
    issued timestamptz
);
CREATE INDEX project_invoices ON invoices(work_id);
CREATE TABLE payments (
    id serial PRIMARY KEY,
    invoice_id integer NOT NULL REFERENCES invoices,
    amount bigint NOT NULL CHECK (amount>0),
    received timestamptz NOT NULL DEFAULT now(),
    received_by integer NOT NULL REFERENCES employees,
    reversed timestamptz,
    reversed_by integer REFERENCES employees,
    reason text NOT NULL DEFAULT ''
);
CREATE INDEX invoice_payments ON payments(invoice_id);

-- +goose Down
DROP TABLE payments,invoices;

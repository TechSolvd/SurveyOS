-- +goose Up
ALTER TABLE documents ADD CONSTRAINT project_document UNIQUE(work_id,id);
ALTER TABLE proposals ADD CONSTRAINT project_proposal UNIQUE(work_id,id);
CREATE TABLE research_documents (
    work_id integer NOT NULL,
    source_id integer NOT NULL,
    document_id integer NOT NULL,
    PRIMARY KEY(source_id,document_id),
    FOREIGN KEY(work_id,source_id) REFERENCES sources(work_id,id),
    FOREIGN KEY(work_id,document_id) REFERENCES documents(work_id,id)
);
CREATE TABLE proposal_documents (
    work_id integer NOT NULL,
    proposal_id integer NOT NULL,
    document_id integer NOT NULL,
    PRIMARY KEY(proposal_id,document_id),
    FOREIGN KEY(work_id,proposal_id) REFERENCES proposals(work_id,id),
    FOREIGN KEY(work_id,document_id) REFERENCES documents(work_id,id)
);
CREATE TABLE services (
    id serial PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK(btrim(name)<>''),
    active boolean NOT NULL DEFAULT true
);
-- +goose Down
DROP TABLE services,proposal_documents,research_documents;
ALTER TABLE proposals DROP CONSTRAINT project_proposal;
ALTER TABLE documents DROP CONSTRAINT project_document;

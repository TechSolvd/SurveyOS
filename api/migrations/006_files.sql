-- +goose Up
create table storage(id int generated always as identity primary key,endpoint text not null,bucket text not null,region text not null,
 credentials bytea not null,active boolean not null default false,revision int not null default 1,unique(endpoint,bucket));
create unique index current_storage on storage(active) where active;
alter table proposals add unique(id,project);
create table documents(id int generated always as identity primary key,project int not null references projects,
 category text not null check(category in ('Research','Project','Proposal','Billing','Deliverable')),
 name text not null,version int not null,storage int not null references storage,object_key text unique not null,
 checksum bytea not null,verified boolean not null default false,actor int not null references employees,created timestamptz not null default now(),
 source int,proposal int,visible boolean not null default false,unique(project,category,name,version),
 foreign key(source,project) references sources(id,project),foreign key(proposal,project) references proposals(id,project),
 check(not visible or category='Deliverable'));
-- +goose Down
drop table documents,storage;

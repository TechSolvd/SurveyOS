-- +goose Up
create extension if not exists btree_gist;
create table assignments(project int references projects,employee int references employees,
 responsibility text check(responsibility in ('Project manager','Researcher','Field crew','Drafter','Checker')),
 primary key(project,employee,responsibility));
create table tasks(id int generated always as identity primary key,project int not null references projects,
 employee int not null references employees,description text not null check(trim(description)<>''),
 due date,status text not null default 'Open' check(status in ('Open','Completed','Cancelled')));
create index project_tasks on tasks(project,status);
create table visits(id int generated always as identity primary key,project int not null references projects,
 activity text not null check(trim(activity)<>''),location text not null,starts timestamptz not null,ends timestamptz not null,
 visible boolean not null default false,status text not null default 'Planned' check(status in ('Planned','Confirmed','Completed','Cancelled')),
 check(ends>starts),unique(id,starts,ends));
create index project_visits on visits(project,status);
-- Only open reservations participate in conflict checking. The visit retains its crew.
create table crew(visit int,employee int references employees,starts timestamptz not null,ends timestamptz not null,
 reserved boolean not null default true,primary key(visit,employee),
 foreign key(visit,starts,ends) references visits(id,starts,ends),
 exclude using gist(employee with =,tstzrange(starts,ends,'[)') with &&) where(reserved));
create table effort(id int generated always as identity primary key,project int not null references projects,
 employee int not null references employees,worked date not null,activity text not null
 check(activity in ('Research','Travel','Fieldwork','Drafting','Review','Administration')),
 hours numeric(8,2) not null check(hours>0),billable boolean not null,notes text not null,
 replaces int unique references effort,recorded timestamptz not null default now());
create index effort_project on effort(project,employee);
create view current_effort as select * from effort e where not exists(select from effort correction where correction.replaces=e.id);
create table updates(id int generated always as identity primary key,project int not null references projects,status text not null,body text not null,
 visible boolean not null default false,at timestamptz not null default now());
-- +goose Down
drop view current_effort;
drop table updates,effort,crew,visits,tasks,assignments;

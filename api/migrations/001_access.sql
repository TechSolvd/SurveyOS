-- +goose Up
create table roles(
 id int generated always as identity primary key,
 name text unique not null check(trim(name)<>''),
 privileged boolean not null default false,
 active boolean not null default true,
 revision int not null default 1
);
create unique index sole_admin_role on roles(privileged) where privileged;
create table permissions(code text primary key);
insert into permissions values ('operations'),('company'),('employees'),('hr'),('accounting'),('invoicing'),('payments'),('performance'),('project_time');
insert into roles(name,privileged) values ('SuperUser',true),('Company Admin',false),('Employee',false);
create table grants(role_id int references roles, code text references permissions,primary key(role_id,code));
insert into grants select id,code from roles cross join permissions where name<>'Employee' or code='operations';
create table company(id boolean primary key default true check(id),name text not null,contact text not null default '',business text not null default '',revision int not null default 1);
insert into company(name) values ('GeoNexa');
create table offices(id int generated always as identity primary key,name text unique not null check(trim(name)<>''),address text not null,zone text not null,revision int not null default 1);
create table employees(
 id int generated always as identity primary key,
 subject text unique not null check(trim(subject)<>''),
 name text not null check(trim(name)<>''), initials text not null,
 title text not null check(title in ('IT','Office Admin','Researcher','Survey Technician','CAD Technician','PLS')),
 email text not null,phone text not null default '',
 role_id int not null references roles,active boolean not null default true,revision int not null default 1
);
create table memberships(employee int references employees,office int references offices,primary key(employee,office));
create table hr(id int generated always as identity primary key,employee int not null references employees,recorded date not null,note text not null);
create table sessions(digest bytea primary key,employee int not null references employees,expires timestamptz not null);
create index sessions_employee on sessions(employee);
create table identity_config(id boolean primary key default true check(id),issuer text not null,client text not null,secret bytea not null,revision int not null default 1);
create table audit(id bigint generated always as identity primary key,at timestamptz not null default now(),actor int not null references employees,action text not null,details jsonb not null);
create table retries(actor int references employees,key uuid,signature bytea not null,expires timestamptz not null,result jsonb not null,primary key(actor,key));
-- +goose StatementBegin
create function immutable_history() returns trigger language plpgsql as $$
begin raise exception 'History is permanent'; end $$;
-- +goose StatementEnd
create trigger protect_history before update or delete on audit for each row execute function immutable_history();
-- +goose Down
drop table retries,audit,identity_config,sessions,hr,memberships,employees,offices,company,grants,permissions,roles;
drop function immutable_history();

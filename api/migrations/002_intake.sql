-- +goose Up
create table clients(
 id int generated always as identity primary key,office int not null references offices,
 kind text not null check(kind in ('Individual','Company')),name text not null check(trim(name)<>''),
 email text not null,phone text not null,billing text not null,revision int not null default 1,unique(id,office)
);
create index client_office on clients(office);
create table contacts(
 id int generated always as identity primary key, client int not null references clients,
 name text not null check(trim(name)<>''),email text not null,phone text not null,
 primary_contact boolean not null,manager boolean not null,accounting boolean not null,
 company_access boolean not null default false,billing_access boolean not null default false,
 unique(id,client)
);
create unique index one_primary on contacts(client) where primary_contact;
create table sites(
 id int generated always as identity primary key,client int not null references clients,
 name text not null check(trim(name)<>''),service text not null check(trim(service)<>''),
 owner text not null,address text not null,city text not null,county text not null,state text not null,zip text not null,
 township text not null,parcel text not null,tax_map text not null,subdivision text not null,lot text not null,notes text not null,
 revision int not null default 1,check(trim(address)<>'' or trim(parcel)<>''),unique(id,client)
);
create table leads(
 id int generated always as identity primary key,site int unique not null references sites,
 source text not null,fee numeric(14,2) check(fee>=0),status text not null default 'Inquiry'
 check(status in ('Inquiry','Qualified','Converted','Lost','Archived')),reminder date,revision int not null default 1
);
create table followups(id int generated always as identity primary key,lead int not null references leads,
 actor int not null references employees,at timestamptz not null default now(),notes text not null,status text not null);
create table counters(year int primary key,last int not null check(last between 1 and 9999));
-- +goose StatementBegin
create function next_number(on_date date) returns text language sql as $$
 insert into counters values(extract(year from on_date)::int,1)
 on conflict(year) do update set last=counters.last+1
 returning to_char(on_date,'YY')||lpad(last::text,4,'0')
$$;
-- +goose StatementEnd
create table projects(
 id int generated always as identity primary key,site int not null references sites,client int not null,
 foreign key(site,client) references sites(id,client),unique(id,client),
 number text unique not null check(number ~ '^[0-9]{6}$'),
 stage text not null check(stage in ('Proposed','Rejected','Research','Fieldwork','Drafting','Review','Rework','Delivery','Completed','Cancelled')),
 created timestamptz not null default now(),entered timestamptz not null default now(),started timestamptz,closed timestamptz,
 held boolean not null default false,archived boolean not null default false,
 deadline date,hours numeric(10,2) check(hours>=0),points int check(points>=0),collected int check(collected>=0),
 revision int not null default 1
);
create index project_client on projects(client);
create table project_contacts(project int,client int,contact int,access boolean not null default false,
 foreign key(project,client) references projects(id,client),foreign key(contact,client) references contacts(id,client),primary key(project,contact));
create table proposals(id int generated always as identity primary key,project int not null references projects,
 number text unique not null,change_order boolean not null,status text not null default 'Draft' check(status in ('Draft','Sent','Accepted','Rejected')),
 revision int not null default 1);
create unique index initial_proposal on proposals(project) where not change_order;
create table terms(proposal int references proposals,revision int,scope text not null,exclusions text not null,
 assumptions text not null,fee numeric(14,2) not null check(fee>=0),deposit text not null,timeline text not null,
 notes text not null,actor int not null references employees,created timestamptz not null default now(),primary key(proposal,revision));
create table decisions(proposal int primary key references proposals,maker text not null check(trim(maker)<>''),decided date not null,
 evidence text not null check(trim(evidence)<>''),actor int not null references employees);
create table history(id int generated always as identity primary key,project int not null references projects,
 actor int not null references employees,at timestamptz not null default now(),action text not null,details jsonb not null);
create trigger preserve_history before update or delete on history for each row execute function immutable_history();
create index project_history on history(project,id);
create table recent(employee int references employees,project int references projects,viewed timestamptz not null default now(),primary key(employee,project));
-- +goose Down
drop table recent,history,decisions,terms,proposals,project_contacts,projects;
drop function next_number(date);
drop table counters,followups,leads,sites,contacts,clients;

-- +goose Up
create table parcels(id int generated always as identity primary key,project int not null references projects,
 kind text not null check(kind in ('Subject','Parent','Adjoining','Lot')),identifier text not null,owner text not null,
 subdivision text not null,lot text not null,parent int,adjoins int,unique(id,project),
 foreign key(parent,project) references parcels(id,project),foreign key(adjoins,project) references parcels(id,project));
create table sources(id int generated always as identity primary key,project int not null references projects,
 kind text not null,name text not null,recorded date,jurisdiction text not null,book text not null,page text not null,
 instrument text not null,unique(id,project),unique(id,project,kind));
create table findings(id int generated always as identity primary key,project int not null references projects,
 parcel int not null,kind text not null,grantor text not null,grantee text not null,body text not null,done boolean not null,
 deed int,deed_kind text generated always as ('Deed') stored,actor int not null references employees,at timestamptz not null default now(),
 foreign key(parcel,project) references parcels(id,project),foreign key(deed,project,deed_kind) references sources(id,project,kind),
 check(kind<>'Transfer' or (deed is not null and trim(grantor)<>'' and trim(grantee)<>'')),unique(id,project));
create table citations(finding int,source int,project int not null,primary key(finding,source),
 foreign key(finding,project) references findings(id,project),foreign key(source,project) references sources(id,project));
create table production(id int generated always as identity primary key,project int not null references projects,
 kind text not null,label text not null,notes text not null,parcel int,source int,
 northing numeric,easting numeric,elevation numeric,system text not null,horizontal text not null,vertical text not null,
 units text not null,geoid text not null,scale numeric,bearing text not null,
 area numeric check(area>=0),plan text not null,homeowner text not null,deliverable text not null,ordered date,completed date,
 actor int not null references employees,at timestamptz not null default now(),corrects int unique,unique(id,project),
 foreign key(parcel,project) references parcels(id,project),foreign key(source,project) references sources(id,project),
 foreign key(corrects,project) references production(id,project));
-- +goose Down
drop table production,citations,findings,sources,parcels;

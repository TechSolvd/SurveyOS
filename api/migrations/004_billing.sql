-- +goose Up
create table invoices(id int generated always as identity primary key,project int not null references projects,
 number text unique not null check(trim(number)<>''),amount numeric(14,2) not null check(amount>0 and amount<'Infinity'),
 due date not null,issued date,notes text not null,revision int not null default 1);
create index invoice_project on invoices(project);
create table payments(id int generated always as identity primary key,invoice int not null references invoices,
 amount numeric(14,2) not null check(amount>0 and amount<'Infinity'),paid date not null,reference text not null,
 actor int not null references employees,recorded timestamptz not null default now());
create index payment_invoice on payments(invoice);
create table reversals(payment int primary key references payments,reason text not null check(trim(reason)<>''),
 actor int not null references employees,recorded timestamptz not null default now());
create trigger protect_payments before update or delete on payments for each row execute function immutable_history();
create trigger protect_reversals before update or delete on reversals for each row execute function immutable_history();
create view balances as select i.*,coalesce(sum(p.amount) filter(where r.payment is null),0) received,
 i.amount-coalesce(sum(p.amount) filter(where r.payment is null),0) outstanding
 from invoices i left join payments p on p.invoice=i.id left join reversals r on r.payment=p.id group by i.id;
-- +goose Down
drop view balances;
drop table reversals,payments,invoices;

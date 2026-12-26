-- name: EffectiveAccess :one
select e.id,e.name,r.privileged,
 array(select code from grants where role_id=r.id)::text[] as permissions,
 array(select office from memberships where employee=e.id)::int[] as offices
from sessions s
join employees e on e.id=s.employee
join roles r on r.id=e.role_id
where digest=$1 and expires>now() and e.active and r.active;

-- name: MayManageRole :one
select not exists (
 select t.code from grants t where t.role_id=sqlc.arg(target)
 except
 select g.code from grants g join employees e on e.role_id=g.role_id
 where e.id=sqlc.arg(actor)
) as allowed;

-- name: Offices :many
SELECT * FROM offices ORDER BY name;

-- name: AddOffice :one
INSERT INTO offices(name,address,zone) VALUES ($1,$2,$3) RETURNING id;

-- name: Staff :many
SELECT e.*,r.privileged,ARRAY(SELECT office_id FROM memberships WHERE employee_id=e.id)::int[] AS offices
FROM employees e JOIN roles r ON r.id=e.role_id ORDER BY e.name;

-- name: AddEmployee :one
INSERT INTO employees(subject,name,email,phone,title,initials,role_id,active)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id;

-- name: EditEmployee :one
UPDATE employees SET subject=$1,name=$2,email=$3,phone=$4,title=$5,initials=$6,role_id=$7,active=$8,version=version+1
WHERE id=$9 AND version=$10 RETURNING id;

-- name: RemoveMemberships :exec
DELETE FROM memberships WHERE employee_id=$1;

-- name: AssignOffice :exec
INSERT INTO memberships(employee_id,office_id) VALUES ($1,$2);

-- name: RevokeSessions :exec
DELETE FROM sessions WHERE employee_id=$1;

-- name: HasAdmin :one
SELECT EXISTS(SELECT FROM employees e JOIN roles r ON e.role_id=r.id WHERE e.active AND r.privileged);

-- name: OfficeZone :one
SELECT zone FROM offices WHERE id=$1;

-- name: CompanyInfo :one
SELECT * FROM company WHERE id;

-- name: UpdateCompany :execrows
UPDATE company SET name=$1,business=$2,email=$3,phone=$4,address=$5,version=version+1
WHERE id AND version=$6;

-- name: EditOffice :execrows
UPDATE offices SET name=$1,zone=$2,address=$3,version=version+1
WHERE id=$4 AND version=$5;

-- name: HRRecords :many
SELECT h.*,e.name FROM hr_records h JOIN employees e ON e.id=h.author
WHERE h.employee_id=$1 ORDER BY h.recorded DESC;

-- name: AddRecord :exec
INSERT INTO hr_records(employee_id,author,note) VALUES($1,$2,$3);

-- name: Services :many
SELECT * FROM services WHERE active OR sqlc.arg(manage)::boolean ORDER BY name;

-- name: CreateService :exec
INSERT INTO services(name) VALUES ($1);

-- name: SetService :execrows
UPDATE services SET active=$1 WHERE id=$2 AND active<>$1;

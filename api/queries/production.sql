-- name: Settings :one
SELECT * FROM survey_settings WHERE work_id=$1;

-- name: SaveSettings :execrows
INSERT INTO survey_settings(work_id,title_block,coordinate_system,horizontal_datum,vertical_datum,units,geoid,scale_factor,bearing_basis)
VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT(work_id) DO UPDATE SET title_block=$2,coordinate_system=$3,horizontal_datum=$4,vertical_datum=$5,
units=$6,geoid=$7,scale_factor=$8,bearing_basis=$9,version=survey_settings.version+1
WHERE survey_settings.version=sqlc.arg(expected)::int;

-- name: ControlPoints :many
SELECT * FROM control_points WHERE work_id=$1 ORDER BY label;

-- name: AddControl :one
INSERT INTO control_points(work_id,label,benchmark,ngs,northing,easting,elevation,notes)
VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id;

-- name: PlatItems :many
SELECT p.*,coalesce(area::text,'')::text AS area_text FROM plat_items p WHERE work_id=$1 ORDER BY kind,id;

-- name: TotalArea :one
SELECT coalesce(sum(area)::text,'')::text FROM plat_items WHERE work_id=$1;

-- name: AddItem :one
INSERT INTO plat_items(work_id,kind,label,details,source_id,area,author)
VALUES($1,$2,$3,$4,$5,nullif(sqlc.arg(measurement)::text,'')::numeric,$6) RETURNING id;

-- name: EditItem :one
UPDATE plat_items SET label=$1,details=$2,source_id=$3,area=nullif(sqlc.arg(measurement)::text,'')::numeric,version=version+1
WHERE id=$4 AND work_id=$5 AND kind=$6 AND version=$7 RETURNING id;

-- name: Lots :many
SELECT * FROM lots WHERE work_id=$1 ORDER BY number;

-- name: Deliverables :many
SELECT d.* FROM lot_deliverables d JOIN lots l ON l.id=d.lot_id WHERE l.work_id=$1 ORDER BY d.ordered;

-- name: AddLot :one
INSERT INTO lots(work_id,number,house_plan,homeowner) VALUES($1,$2,$3,$4) RETURNING id;

-- name: AddDeliverable :execrows
INSERT INTO lot_deliverables(lot_id,name,ordered,completed)
SELECT l.id,$1,$2,$3 FROM lots l WHERE l.id=$4 AND l.work_id=$5;

-- name: CompleteDeliverable :execrows
UPDATE lot_deliverables d SET completed=$1 FROM lots l
WHERE d.id=$2 AND l.id=d.lot_id AND l.work_id=$3 AND d.completed IS NULL;

-- name: EditControl :one
UPDATE control_points SET label=$1,benchmark=$2,ngs=$3,northing=$4,easting=$5,elevation=$6,
notes=$7,version=version+1 WHERE id=$8 AND work_id=$9 AND version=$10 RETURNING id;

-- name: EditLot :one
UPDATE lots SET number=$1,house_plan=$2,homeowner=$3,version=version+1
WHERE id=$4 AND work_id=$5 AND version=$6 RETURNING id;

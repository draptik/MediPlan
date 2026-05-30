-- name: ListMedications :many
SELECT * FROM medications ORDER BY name;

-- name: GetMedication :one
SELECT * FROM medications WHERE id = $1;

-- name: CreateMedication :one
INSERT INTO medications (name, package_size, current_supply, daily_dose, reorder_threshold_days, notes, last_updated)
VALUES ($1, $2, $2, $3, $4, $5, now())
RETURNING *;

-- name: UpdateMedication :one
UPDATE medications
SET name                   = $2,
    package_size           = $3,
    daily_dose             = $4,
    reorder_threshold_days = $5,
    notes                  = $6
WHERE id = $1
RETURNING *;

-- name: UpdateSupply :one
UPDATE medications
SET current_supply = $2,
    last_updated   = now(),
    ordered_at     = NULL
WHERE id = $1
RETURNING *;

-- name: MarkOrdered :one
UPDATE medications
SET ordered_at = CASE WHEN ordered_at IS NOT NULL THEN NULL ELSE now() END
WHERE id = $1
RETURNING *;

-- name: SetOrderedAt :one
UPDATE medications
SET ordered_at = $2
WHERE id = $1
RETURNING *;

-- name: DeleteMedication :exec
DELETE FROM medications WHERE id = $1;

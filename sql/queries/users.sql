-- name: CreateUser :one
INSERT INTO users (
    id,
    created_at,
    updated_at,
    email,
    hashed_password
) VALUES (gen_random_uuid(), NOW(), NOW(), $1, $2)
RETURNING *;

-- name: ResetUserTable :exec
DELETE FROM users;

-- name: GetUserByEmail :one
SELECT id, created_at, updated_at, email, hashed_password, is_chirpy_red FROM users WHERE email = $1;

-- name: UpdateUserByID :one
UPDATE users SET 
updated_at = NOW(), 
email = $2, 
hashed_password = $3 
WHERE id = $1
RETURNING id, created_at, updated_at, email, hashed_password, is_chirpy_red;

-- name: UpdateToChirpRed :one
UPDATE users SET updated_at = NOW(), is_chirpy_red = $2 WHERE id = $1
RETURNING id, created_at, updated_at, email, hashed_password, is_chirpy_red;
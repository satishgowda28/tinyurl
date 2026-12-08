-- name: CreateUrlData :one
INSERT INTO urldata (original_url, short_code, expires_at)
VALUES ($1, $2, $3)
RETURNING *;
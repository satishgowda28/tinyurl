-- name: CreateUrlData :one
INSERT INTO urldata (original_url, short_code, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUrlDataByShortCode :one
SELECT * FROM urldata
WHERE short_code = $1;

-- name: UpdateActiveValue :exec
UPDATE urldata SET is_active=false
WHERE short_code=$1;

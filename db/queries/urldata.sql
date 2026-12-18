-- name: CreateUrlData :one
INSERT INTO urldata (original_url, short_code, expires_at)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUrlDataByShortCode :one
SELECT original_url, is_active, expires_at FROM urldata
WHERE short_code = $1;

-- name: UpdateActiveValue :exec
UPDATE urldata SET is_active=false
WHERE short_code=$1;

-- name: CreateClickEvent :exec
INSERT INTO click_events (short_code, ip_address, user_agent, referrer)
VALUES ($1, $2, $3, $4);

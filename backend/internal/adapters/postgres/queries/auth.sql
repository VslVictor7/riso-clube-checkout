-- name: InsertDemoUser :exec
INSERT INTO users (email, password_salt, password_hash)
VALUES ($1, $2, $3)
ON CONFLICT (email) DO NOTHING;

-- name: FindCredentials :one
SELECT id, password_salt, password_hash FROM users WHERE email = $1;

-- name: InsertSession :exec
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3);

-- name: FindSessionUser :one
SELECT users.id, users.email FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

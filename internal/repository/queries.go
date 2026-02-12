package repository

const (
	createUserQuery = `
		INSERT INTO users (username, email, password, created_at, updated_at)
		VALUES (:username, :email, :password, NOW(), NOW())
		RETURNING id
	`
	getUserByEmailQuery = `
		SELECT id, username, email, password, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	getUserByIDQuery = `
		SELECT id, username, email, password, created_at, updated_at
		FROM users
		WHERE id = $1
	`
)

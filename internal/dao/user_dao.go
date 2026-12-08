package dao

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"uttc/hackathon/internal/model"
)

func RegisterUserDAO(db *sql.DB, user model.User) error {
	_, err := db.Exec(
		`INSERT INTO users (id, email, password_hash, username)
		VALUES (?, ?, ?, ?)`,
		user.ID, user.Email, string(user.PasswordHash), user.Username,
	)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return fmt.Errorf("%w: email already registered", model.ErrConflict)
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func GetUserByEmailDAO(db *sql.DB, email string) (model.User, error) {
	var user model.User
	err := db.QueryRow(
		`SELECT id, email, password_hash, username FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, model.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select user by email: %w", err)
	}
	return user, nil
}

func CreateSessionDAO(db *sql.DB, tokenHash, userID string, expiresAt time.Time) error {
	_, err := db.Exec(
		`INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES (?, ?, ?)`,
		tokenHash, userID, expiresAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func GetUserBySessionHashDAO(db *sql.DB, tokenHash string) (model.User, error) {
	var user model.User
	err := db.QueryRow(
		`SELECT u.id, u.email, u.username FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > UTC_TIMESTAMP()`,
		tokenHash,
	).Scan(&user.ID, &user.Email, &user.Username)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select session user: %w", err)
	}
	return user, nil
}

package dao

import (
	"database/sql"
	"fmt"

	"uttc/db/model"
)

// ユーザー検索
func SearchUserDAO(db *sql.DB, name string) ([]model.User, error) {
	rows, err := db.Query(
		"SELECT id, name, age FROM user WHERE name = ?",
		name,
	)
	if err != nil {
		return nil, fmt.Errorf("fail: cannot SELECT from user table: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User

		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("fail: rows.Err: %w", err)
	}

	return users, nil
}

// ユーザー登録
func RegisterUserDAO(db *sql.DB, user model.User) (error) {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("fail: db.Begin: %w", err)
	}

	defer tx.Rollback()

	_, err = tx.Exec(
		"INSERT INTO user (id, name, age) VALUES (?, ?, ?)",
		user.ID, user.Name, user.Age,
	)
	if err != nil {
		return fmt.Errorf("fail: tx.Exec: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("fail: tx.Commit: %w", err)
	}

	return nil
}

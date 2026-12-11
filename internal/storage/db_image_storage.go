package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/model"
)

type DBImageStorage struct {
	db *sql.DB
}

func NewDBImageStorage(db *sql.DB) *DBImageStorage {
	return &DBImageStorage{db: db}
}

func (s *DBImageStorage) Upload(ctx context.Context, data []byte, contentType string) (string, error) {
	if len(data) == 0 {
		return "", model.ErrInvalid
	}
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return "", model.ErrInvalid
	}
	id := ulid.Make().String()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO uploaded_images (id, content_type, data) VALUES (?, ?, ?)`,
		id, contentType, data,
	)
	if err != nil {
		return "", fmt.Errorf("store uploaded image in db: %w", err)
	}
	return "/api/uploads/images/" + id, nil
}

func (s *DBImageStorage) Get(ctx context.Context, id string) ([]byte, string, error) {
	var data []byte
	var contentType string
	err := s.db.QueryRowContext(ctx,
		`SELECT data, content_type FROM uploaded_images WHERE id = ?`,
		id,
	).Scan(&data, &contentType)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", model.ErrNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("load uploaded image from db: %w", err)
	}
	return data, contentType, nil
}

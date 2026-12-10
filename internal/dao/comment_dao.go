package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

type CommentRepository interface {
	ListCommentsByItemDAO(context.Context, string) ([]model.ItemComment, error)
	CreateCommentDAO(context.Context, model.ItemComment) (model.ItemComment, error)
}

type commentDAO struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) CommentRepository {
	return &commentDAO{db: db}
}

func (r *commentDAO) ListCommentsByItemDAO(ctx context.Context, itemID string) ([]model.ItemComment, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT c.id, c.item_id, c.user_id, u.username, COALESCE(u.avatar_data, ''),
		        (c.user_id = i.seller_id) AS is_seller, c.content, c.created_at
		FROM item_comments c
		JOIN users u ON u.id = c.user_id
		JOIN items i ON i.id = c.item_id
		WHERE c.item_id = ?
		ORDER BY c.created_at ASC, c.id ASC`,
		itemID,
	)
	if err != nil {
		return nil, fmt.Errorf("list item comments: %w", err)
	}
	defer rows.Close()

	comments := make([]model.ItemComment, 0)
	for rows.Next() {
		var comment model.ItemComment
		if err := rows.Scan(
			&comment.ID, &comment.ItemID, &comment.UserID, &comment.Username,
			&comment.AvatarData, &comment.IsSeller, &comment.Content, &comment.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan item comment: %w", err)
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate item comments: %w", err)
	}
	return comments, nil
}

func (r *commentDAO) CreateCommentDAO(ctx context.Context, comment model.ItemComment) (model.ItemComment, error) {
	var sellerID string
	err := r.db.QueryRowContext(ctx, `SELECT seller_id FROM items WHERE id = ?`, comment.ItemID).Scan(&sellerID)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ItemComment{}, model.ErrNotFound
	}
	if err != nil {
		return model.ItemComment{}, fmt.Errorf("find item for comment: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO item_comments (id, item_id, user_id, content)
		VALUES (?, ?, ?, ?)`,
		comment.ID, comment.ItemID, comment.UserID, comment.Content,
	)
	if err != nil {
		return model.ItemComment{}, fmt.Errorf("insert item comment: %w", err)
	}

	var avatarData sql.NullString
	if err := r.db.QueryRowContext(ctx,
		`SELECT username, avatar_data FROM users WHERE id = ?`,
		comment.UserID,
	).Scan(&comment.Username, &avatarData); err == nil && avatarData.Valid {
		comment.AvatarData = avatarData.String
	}
	comment.IsSeller = comment.UserID == sellerID
	return comment, nil
}

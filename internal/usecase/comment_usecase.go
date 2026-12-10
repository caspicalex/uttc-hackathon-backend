package usecase

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type CommentService interface {
	ListCommentsUsecase(context.Context, string) ([]model.ItemComment, error)
	CreateCommentUsecase(context.Context, string, model.User, string) (model.ItemComment, error)
}

type commentUsecase struct {
	repository dao.CommentRepository
}

func NewCommentService(repo dao.CommentRepository) CommentService {
	return &commentUsecase{repository: repo}
}

func (s *commentUsecase) ListCommentsUsecase(ctx context.Context, itemID string) ([]model.ItemComment, error) {
	itemID = strings.TrimSpace(itemID)
	if itemID == "" {
		return nil, model.ErrInvalid
	}
	return s.repository.ListCommentsByItemDAO(ctx, itemID)
}

func (s *commentUsecase) CreateCommentUsecase(ctx context.Context, itemID string, author model.User, content string) (model.ItemComment, error) {
	itemID = strings.TrimSpace(itemID)
	content = strings.TrimSpace(content)
	if itemID == "" || content == "" || utf8.RuneCountInString(content) > 1000 {
		return model.ItemComment{}, model.ErrInvalid
	}
	comment := model.ItemComment{
		ID:        ulid.Make().String(),
		ItemID:    itemID,
		UserID:    author.ID,
		Username:  author.Username,
		Content:   content,
		CreatedAt: time.Now().UTC(),
	}
	return s.repository.CreateCommentDAO(ctx, comment)
}

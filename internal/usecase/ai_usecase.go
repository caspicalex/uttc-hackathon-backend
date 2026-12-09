package usecase

import (
	"context"
	"fmt"
	"strings"

	"uttc/hackathon/internal/ai"
	"uttc/hackathon/internal/model"
)

type AIService interface {
	GenerateDescriptionUsecase(context.Context, string, string, string) (string, error)
}

type aiUsecase struct{}

func NewAIService() AIService {
	return &aiUsecase{}
}

func (s *aiUsecase) GenerateDescriptionUsecase(ctx context.Context, title, category, quality string) (string, error) {
	title = strings.TrimSpace(title)
	category = strings.TrimSpace(category)
	if title == "" || category == "" {
		return "", model.ErrInvalid
	}
	description, err := ai.GenerateDescription(ctx, title, category, quality)
	if err != nil {
		return "", fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	return description, nil
}

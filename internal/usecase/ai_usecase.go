package usecase

import (
	"context"
	"fmt"
	"strings"

	"uttc/hackathon/internal/ai"
	"uttc/hackathon/internal/model"
)

func GenerateDescriptionUsecase(ctx context.Context, title, category, quality string) (string, error) {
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

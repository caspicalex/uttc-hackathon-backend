package usecase

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"uttc/hackathon/internal/ai"
	"uttc/hackathon/internal/model"
)

type AIService interface {
	GenerateDescriptionUsecase(context.Context, string, string, string, ai.DescriptionOptions) (string, error)
	GenerateListingChatUsecase(context.Context, string, string, string, string, []ai.ChatMessage, string) (string, error)
	ModerateProductUsecase(context.Context, string, string, []ai.Image) (ai.ModerationResult, error)
	GenerateSiteChatUsecase(context.Context, []ai.ChatMessage, string) (ai.SiteChatReply, error)
	GenerateSearchIntentUsecase(context.Context, string, []ai.SearchRefinement) (ai.SearchIntent, error)
}

type aiUsecase struct{}

func NewAIService() AIService {
	return &aiUsecase{}
}

func (s *aiUsecase) GenerateDescriptionUsecase(
	ctx context.Context,
	title, category, quality string,
	options ai.DescriptionOptions,
) (string, error) {
	title = strings.TrimSpace(title)
	category = strings.TrimSpace(category)
	options.Subcategory = strings.TrimSpace(options.Subcategory)
	if title == "" || category == "" || utf8.RuneCountInString(title) > 255 ||
		utf8.RuneCountInString(category) > 100 || utf8.RuneCountInString(quality) > 30 ||
		utf8.RuneCountInString(options.Subcategory) > 100 {
		return "", model.ErrInvalid
	}

	isStructured := options.Style == "structured" || len(options.Details) > 0 || len(options.SellerNotes) > 0 ||
		(options.Style == "" && options.CharacterLimit == 0)

	if isStructured {
		options.Style = "structured"
		if len(options.Details) > 20 || len(options.SellerNotes) > 10 {
			return "", model.ErrInvalid
		}
		cleanedDetails := make(map[string]string, len(options.Details))
		for k, v := range options.Details {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k == "" || v == "" {
				continue
			}
			if utf8.RuneCountInString(k) > 60 || utf8.RuneCountInString(v) > 300 {
				return "", model.ErrInvalid
			}
			cleanedDetails[k] = v
		}
		options.Details = cleanedDetails
		cleanedNotes := make([]string, 0, len(options.SellerNotes))
		for _, note := range options.SellerNotes {
			note = strings.TrimSpace(note)
			if note == "" {
				continue
			}
			if utf8.RuneCountInString(note) > 120 {
				return "", model.ErrInvalid
			}
			cleanedNotes = append(cleanedNotes, note)
		}
		options.SellerNotes = cleanedNotes
		description, err := ai.NewVertexGenerator().GenerateDescription(ctx, title, category, quality, options)
		if err != nil {
			return "", fmt.Errorf("%w: %w", model.ErrUpstream, err)
		}
		if utf8.RuneCountInString(description) > 2000 {
			description = string([]rune(description)[:2000])
		}
		return description, nil
	}

	if options.Style == "" {
		options.Style = "friendly"
	}
	if options.CharacterLimit == 0 {
		options.CharacterLimit = 100
	}
	if (options.Style != "friendly" && options.Style != "simple" && options.Style != "polite") ||
		(options.CharacterLimit != 100 && options.CharacterLimit != 200 && options.CharacterLimit != 300) {
		return "", model.ErrInvalid
	}
	description, err := ai.NewVertexGenerator().GenerateDescription(ctx, title, category, quality, options)
	if err != nil {
		return "", fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	if utf8.RuneCountInString(description) > options.CharacterLimit {
		return "", fmt.Errorf("%w: generated description exceeds %d characters", model.ErrUpstream, options.CharacterLimit)
	}
	return description, nil
}

func (s *aiUsecase) GenerateListingChatUsecase(
	ctx context.Context,
	title, category, quality, description string,
	history []ai.ChatMessage,
	message string,
) (string, error) {
	title = strings.TrimSpace(title)
	category = strings.TrimSpace(category)
	message = strings.TrimSpace(message)
	if message == "" ||
		utf8.RuneCountInString(title) > 255 || utf8.RuneCountInString(category) > 100 ||
		utf8.RuneCountInString(quality) > 30 || utf8.RuneCountInString(description) > 2000 ||
		utf8.RuneCountInString(message) > 2000 || len(history) > 10 {
		return "", model.ErrInvalid
	}
	for index := range history {
		history[index].Content = strings.TrimSpace(history[index].Content)
		if (history[index].Role != "user" && history[index].Role != "assistant") ||
			history[index].Content == "" || utf8.RuneCountInString(history[index].Content) > 2000 {
			return "", model.ErrInvalid
		}
	}
	reply, err := ai.NewVertexGenerator().GenerateListingChat(ctx, title, category, quality, description, history, message)
	if err != nil {
		return "", fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	return reply, nil
}

func (s *aiUsecase) ModerateProductUsecase(
	ctx context.Context,
	title, description string,
	images []ai.Image,
) (ai.ModerationResult, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" || description == "" || utf8.RuneCountInString(title) > 255 ||
		utf8.RuneCountInString(description) > 2000 || len(images) > 5 {
		return ai.ModerationResult{}, model.ErrInvalid
	}
	totalImageBytes := 0
	for _, image := range images {
		if len(image.Data) == 0 || len(image.Data) > 5<<20 {
			return ai.ModerationResult{}, model.ErrInvalid
		}
		totalImageBytes += len(image.Data)
	}
	if totalImageBytes > 15<<20 {
		return ai.ModerationResult{}, model.ErrInvalid
	}
	result, err := ai.NewVertexGenerator().ModerateProduct(ctx, title, description, images)
	if err != nil {
		return ai.ModerationResult{}, fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	return result, nil
}

func (s *aiUsecase) GenerateSiteChatUsecase(
	ctx context.Context,
	history []ai.ChatMessage,
	message string,
) (ai.SiteChatReply, error) {
	message = strings.TrimSpace(message)
	if message == "" || utf8.RuneCountInString(message) > 1000 || len(history) > 10 {
		return ai.SiteChatReply{}, model.ErrInvalid
	}
	for index := range history {
		history[index].Content = strings.TrimSpace(history[index].Content)
		if (history[index].Role != "user" && history[index].Role != "assistant") ||
			history[index].Content == "" || utf8.RuneCountInString(history[index].Content) > 1000 {
			return ai.SiteChatReply{}, model.ErrInvalid
		}
	}
	reply, err := ai.NewVertexGenerator().GenerateSiteChat(ctx, history, message)
	if err != nil {
		return ai.SiteChatReply{}, fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	return reply, nil
}


func (s *aiUsecase) GenerateSearchIntentUsecase(ctx context.Context, query string, refinements []ai.SearchRefinement) (ai.SearchIntent, error) {
	query = strings.TrimSpace(query)
	if query == "" || utf8.RuneCountInString(query) > 200 || len(refinements) > 3 {
		return ai.SearchIntent{}, model.ErrInvalid
	}
	cleaned := make([]ai.SearchRefinement, 0, len(refinements))
	for _, ref := range refinements {
		q := strings.TrimSpace(ref.Question)
		a := strings.TrimSpace(ref.Answer)
		if q == "" || a == "" || utf8.RuneCountInString(q) > 120 || utf8.RuneCountInString(a) > 80 {
			return ai.SearchIntent{}, model.ErrInvalid
		}
		cleaned = append(cleaned, ai.SearchRefinement{Question: q, Answer: a})
	}
	intent, err := ai.NewVertexGenerator().GenerateSearchIntent(ctx, query, cleaned)
	if err != nil {
		return ai.SearchIntent{}, fmt.Errorf("%w: %w", model.ErrUpstream, err)
	}
	return intent, nil
}

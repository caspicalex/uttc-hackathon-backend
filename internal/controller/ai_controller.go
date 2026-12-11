package controller

import (
	"net/http"

	"uttc/hackathon/internal/ai"
	"uttc/hackathon/internal/usecase"
)

type AIHandler struct {
	aiService usecase.AIService
}

func NewAIHandler(aiService usecase.AIService) *AIHandler {
	return &AIHandler{aiService: aiService}
}

func (h *AIHandler) GenerateDescription(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title          string            `json:"title"`
		Category       string            `json:"category"`
		Subcategory    string            `json:"subcategory"`
		Quality        string            `json:"quality"`
		Style          string            `json:"style"`
		CharacterLimit int               `json:"characterLimit"`
		Details        map[string]string `json:"details"`
		SellerNotes    []string          `json:"sellerNotes"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	description, err := h.aiService.GenerateDescriptionUsecase(
		r.Context(),
		input.Title,
		input.Category,
		input.Quality,
		ai.DescriptionOptions{
			Style:          input.Style,
			CharacterLimit: input.CharacterLimit,
			Subcategory:    input.Subcategory,
			Details:        input.Details,
			SellerNotes:    input.SellerNotes,
		},
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"description": description})
}

func (h *AIHandler) ListingChat(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string           `json:"title"`
		Category    string           `json:"category"`
		Quality     string           `json:"quality"`
		Description string           `json:"description"`
		History     []ai.ChatMessage `json:"history"`
		Message     string           `json:"message"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	reply, err := h.aiService.GenerateListingChatUsecase(
		r.Context(),
		input.Title,
		input.Category,
		input.Quality,
		input.Description,
		input.History,
		input.Message,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"reply": reply})
}

func (h *AIHandler) ModerateProduct(w http.ResponseWriter, r *http.Request) {
	uploads, ok := readImageUploads(w, r, true)
	if !ok {
		return
	}
	images := make([]ai.Image, 0, len(uploads))
	for _, image := range uploads {
		images = append(images, ai.Image{Data: image.data, MIMEType: image.contentType})
	}
	result, err := h.aiService.ModerateProductUsecase(
		r.Context(),
		r.FormValue("title"),
		r.FormValue("description"),
		images,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *AIHandler) SiteChat(w http.ResponseWriter, r *http.Request) {
	var input struct {
		History []ai.ChatMessage `json:"history"`
		Message string           `json:"message"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	reply, err := h.aiService.GenerateSiteChatUsecase(r.Context(), input.History, input.Message)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, reply)
}


func (h *AIHandler) Search(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Query       string                `json:"query"`
		Refinements []ai.SearchRefinement `json:"refinements"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	intent, err := h.aiService.GenerateSearchIntentUsecase(r.Context(), input.Query, input.Refinements)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, intent)
}

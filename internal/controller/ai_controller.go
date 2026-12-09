package controller

import (
	"net/http"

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
		Title    string `json:"title"`
		Category string `json:"category"`
		Quality  string `json:"quality"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	description, err := h.aiService.GenerateDescriptionUsecase(r.Context(), input.Title, input.Category, input.Quality)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"description": description})
}

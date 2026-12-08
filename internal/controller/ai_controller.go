package controller

import (
	"net/http"

	"uttc/hackathon/internal/usecase"
)

func GenerateDescriptionController() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Title    string `json:"title"`
			Category string `json:"category"`
			Quality  string `json:"quality"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		description, err := usecase.GenerateDescriptionUsecase(r.Context(), input.Title, input.Category, input.Quality)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"description": description})
	})
}

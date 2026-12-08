package controller

import (
	"database/sql"
	"net/http"

	"uttc/hackathon/internal/usecase"
)

func CreateConversationController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buyer, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		var input struct {
			ProductID string `json:"productId"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		thread, created, err := usecase.CreateConversationUsecase(db, input.ProductID, buyer.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		writeJSON(w, status, thread)
	})
}

func ListConversationsController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		threads, err := usecase.ListConversationsUsecase(db, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, threads)
	})
}

func ListMessagesController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		messages, err := usecase.ListMessagesUsecase(db, r.PathValue("id"), user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, messages)
	})
}

func SendMessageController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		var input struct {
			Text string `json:"text"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		message, err := usecase.SendMessageUsecase(db, r.PathValue("id"), user.ID, input.Text)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, message)
	})
}

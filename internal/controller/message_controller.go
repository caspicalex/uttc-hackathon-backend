package controller

import (
	"net/http"

	"uttc/hackathon/internal/middleware"
	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

type MessageHandler struct {
	messageService usecase.MessageService
}

func NewMessageHandler(messageService usecase.MessageService) *MessageHandler {
	return &MessageHandler{messageService: messageService}
}

func (h *MessageHandler) CreateConversation(w http.ResponseWriter, r *http.Request) {
	buyer, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		ProductID string `json:"productId"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	thread, created, err := h.messageService.CreateConversationUsecase(r.Context(), input.ProductID, buyer.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, thread)
}

func (h *MessageHandler) ListConversations(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	threads, err := h.messageService.ListConversationsUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, threads)
}

func (h *MessageHandler) ListMessages(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	messages, err := h.messageService.ListMessagesUsecase(r.Context(), r.PathValue("id"), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, messages)
}

func (h *MessageHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		Text string `json:"text"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	message, err := h.messageService.SendMessageUsecase(r.Context(), r.PathValue("id"), user.ID, input.Text)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, message)
}


func (h *MessageHandler) ToggleReaction(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		Emoji string `json:"emoji"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	reactions, err := h.messageService.ToggleReactionUsecase(r.Context(), r.PathValue("id"), user.ID, input.Emoji)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reactions": reactions})
}

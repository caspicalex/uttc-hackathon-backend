package controller

import (
	"net/http"

	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

type UserHandler struct {
	userService usecase.UserService
}

func NewUserHandler(userService usecase.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user := model.User{Username: input.Username, Email: input.Email, Password: input.Password}
	userID, err := h.userService.RegisterUserUsecase(r.Context(), user)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	token, err := h.userService.CreateSessionUsecase(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	user.ID = userID
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "user": user.Public()})
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	user, err := h.userService.LoginUserUsecase(r.Context(), input.Email, input.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	token, err := h.userService.CreateSessionUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user.Public()})
}

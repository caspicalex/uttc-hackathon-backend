package controller

import (
	"errors"
	"net/http"

	"uttc/hackathon/internal/middleware"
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
		if errors.Is(err, model.ErrUnauthorized) {
			writeError(w, http.StatusUnauthorized, "メールアドレスまたはパスワードが正しくありません")
			return
		}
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

func (h *UserHandler) UpdateAvatar(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		AvatarData string `json:"avatarData"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := h.userService.UpdateAvatarUsecase(r.Context(), user.ID, input.AvatarData); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"avatarData": input.AvatarData})
}

func (h *UserHandler) GetShippingAddress(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	address, err := h.userService.GetShippingAddressUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, address)
}

func (h *UserHandler) SaveShippingAddress(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var address model.ShippingAddress
	if !decodeJSON(w, r, &address) {
		return
	}
	if err := h.userService.SaveShippingAddressUsecase(r.Context(), user.ID, address); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, address)
}


func (h *UserHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	enabled, err := h.userService.GetReadReceiptsEnabledUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"sendReadReceipts": enabled})
}

func (h *UserHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		SendReadReceipts bool `json:"sendReadReceipts"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := h.userService.UpdateReadReceiptsEnabledUsecase(r.Context(), user.ID, input.SendReadReceipts); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"sendReadReceipts": input.SendReadReceipts})
}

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
	prefs, err := h.userService.GetUserPreferencesUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, prefs)
}

func (h *UserHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var input struct {
		SendReadReceipts       *bool   `json:"sendReadReceipts"`
		AIAutoReplyEnabled     *bool   `json:"aiAutoReplyEnabled"`
		AIShareScheduleEnabled *bool   `json:"aiShareScheduleEnabled"`
		AIScheduleNote         *string `json:"aiScheduleNote"`
		AIFAQNote              *string `json:"aiFaqNote"`
		NoPets                 *bool   `json:"noPets"`
		NonSmoker              *bool   `json:"nonSmoker"`
		InstantBuyPolicy       *string `json:"instantBuyPolicy"`
		PriceNegotiationPolicy *string `json:"priceNegotiationPolicy"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	current, err := h.userService.GetUserPreferencesUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if input.SendReadReceipts != nil {
		current.SendReadReceipts = *input.SendReadReceipts
	}
	if input.AIAutoReplyEnabled != nil {
		current.AIAutoReplyEnabled = *input.AIAutoReplyEnabled
	}
	if input.AIShareScheduleEnabled != nil {
		current.AIShareScheduleEnabled = *input.AIShareScheduleEnabled
	}
	if input.AIScheduleNote != nil {
		current.AIScheduleNote = *input.AIScheduleNote
	}
	if input.AIFAQNote != nil {
		current.AIFAQNote = *input.AIFAQNote
	}
	if input.NoPets != nil {
		current.NoPets = *input.NoPets
	}
	if input.NonSmoker != nil {
		current.NonSmoker = *input.NonSmoker
	}
	if input.InstantBuyPolicy != nil {
		current.InstantBuyPolicy = *input.InstantBuyPolicy
	}
	if input.PriceNegotiationPolicy != nil {
		current.PriceNegotiationPolicy = *input.PriceNegotiationPolicy
	}
	updated, err := h.userService.UpdateUserPreferencesUsecase(r.Context(), user.ID, current)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

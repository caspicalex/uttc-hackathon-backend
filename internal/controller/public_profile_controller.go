package controller

import (
	"net/http"

	"uttc/hackathon/internal/middleware"
	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

type PublicProfileHandler struct {
	profileService usecase.PublicProfileService
}

func NewPublicProfileHandler(profileService usecase.PublicProfileService) *PublicProfileHandler {
	return &PublicProfileHandler{profileService: profileService}
}

func (h *PublicProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	viewerID := ""
	if viewer, ok := middleware.UserFromContext(r.Context()); ok {
		viewerID = viewer.ID
	}
	profile, err := h.profileService.GetPublicProfileUsecase(r.Context(), r.PathValue("id"), viewerID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (h *PublicProfileHandler) Follow(w http.ResponseWriter, r *http.Request) {
	viewer, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	status, err := h.profileService.FollowUserUsecase(r.Context(), viewer.ID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *PublicProfileHandler) Unfollow(w http.ResponseWriter, r *http.Request) {
	viewer, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	status, err := h.profileService.UnfollowUserUsecase(r.Context(), viewer.ID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

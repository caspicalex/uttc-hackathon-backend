package controller

import (
	"database/sql"
	"net/http"

	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

func RegisterUserController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Username string `json:"username"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		user := model.User{Username: input.Username, Email: input.Email, Password: input.Password}
		userID, err := usecase.RegisterUserUsecase(db, user)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		token, err := usecase.CreateSessionUsecase(db, userID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		user.ID = userID
		writeJSON(w, http.StatusCreated, map[string]any{"token": token, "user": user.Public()})
	})
}

func LoginUserController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		user, err := usecase.LoginUserUsecase(db, input.Email, input.Password)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		token, err := usecase.CreateSessionUsecase(db, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user.Public()})
	})
}

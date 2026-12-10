package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"uttc/hackathon/internal/model"
)

type Authenticator interface {
	AuthenticateUserUsecase(context.Context, string) (model.User, error)
}

type authenticatedUserKey struct{}

func RequireAuth(authenticator Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, prefix) {
			writeAuthError(w, http.StatusUnauthorized, "ログインが必要です")
			return
		}

		user, err := authenticator.AuthenticateUserUsecase(
			r.Context(),
			strings.TrimSpace(strings.TrimPrefix(header, prefix)),
		)
		if errors.Is(err, model.ErrUnauthorized) {
			writeAuthError(w, http.StatusUnauthorized, "ログインが必要です")
			return
		}
		if err != nil {
			log.Printf("authenticate request: %v", err)
			writeAuthError(w, http.StatusInternalServerError, "サーバー内部でエラーが発生しました")
			return
		}

		ctx := context.WithValue(r.Context(), authenticatedUserKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func OptionalAuth(authenticator Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "Bearer "
		header := r.Header.Get("Authorization")
		if strings.HasPrefix(header, prefix) {
			token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
			if user, err := authenticator.AuthenticateUserUsecase(r.Context(), token); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), authenticatedUserKey{}, user))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func UserFromContext(ctx context.Context) (model.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey{}).(model.User)
	return user, ok
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("encode authentication error response: %v", err)
	}
}

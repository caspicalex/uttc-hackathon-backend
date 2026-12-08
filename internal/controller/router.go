package controller

import (
	"database/sql"
	"net/http"
	"strings"

	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

func Handler(db *sql.DB, frontendOrigin string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthController)
	mux.Handle("GET /api/products", ListProductsController(db))
	mux.Handle("GET /api/products/{id}", GetProductController(db))
	mux.Handle("POST /api/products", CreateProductController(db))
	mux.Handle("POST /api/products/{id}/purchase", PurchaseProductController(db))
	mux.Handle("POST /api/auth/register", RegisterUserController(db))
	mux.Handle("POST /api/auth/login", LoginUserController(db))
	mux.Handle("GET /api/me/products", ListMyProductsController(db))
	mux.Handle("GET /api/me/purchases", ListMyPurchasesController(db))
	mux.Handle("POST /api/conversations", CreateConversationController(db))
	mux.Handle("GET /api/conversations", ListConversationsController(db))
	mux.Handle("GET /api/conversations/{id}/messages", ListMessagesController(db))
	mux.Handle("POST /api/conversations/{id}/messages", SendMessageController(db))
	mux.Handle("POST /api/ai/description", GenerateDescriptionController())
	return cors(mux, frontendOrigin)
}

func authenticate(db *sql.DB, r *http.Request) (model.User, error) {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if len(header) < len(prefix) || header[:len(prefix)] != prefix {
		return model.User{}, model.ErrUnauthorized
	}
	return usecase.AuthenticateUserUsecase(db, strings.TrimSpace(header[len(prefix):]))
}

func healthController(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func cors(next http.Handler, frontendOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin == frontendOrigin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package server

import (
	"database/sql"
	"net/http"

	"uttc/hackathon/internal/controller"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/middleware"
	"uttc/hackathon/internal/storage"
	"uttc/hackathon/internal/usecase"
)

func NewHandler(db *sql.DB, frontendOrigin string) http.Handler {
	userService := usecase.NewUserService(dao.NewUserRepository(db))
	productService := usecase.NewProductService(dao.NewProductRepository(db))
	purchaseService := usecase.NewPurchaseService(dao.NewPurchaseRepository(db))
	messageService := usecase.NewMessageService(dao.NewMessageRepository(db))
	commentService := usecase.NewCommentService(dao.NewCommentRepository(db))
	publicProfileService := usecase.NewPublicProfileService(dao.NewPublicProfileRepository(db))
	aiService := usecase.NewAIService()

	userHandler := controller.NewUserHandler(userService)
	productHandler := controller.NewProductHandler(productService)
	purchaseHandler := controller.NewPurchaseHandler(purchaseService)
	messageHandler := controller.NewMessageHandler(messageService)
	commentHandler := controller.NewCommentHandler(commentService)
	publicProfileHandler := controller.NewPublicProfileHandler(publicProfileService)
	aiHandler := controller.NewAIHandler(aiService)
	imageHandler := controller.NewImageHandler(storage.NewDBImageStorage(db))

	withAuth := func(handler http.HandlerFunc) http.Handler {
		return middleware.RequireAuth(userService, handler)
	}
	withOptionalAuth := func(handler http.HandlerFunc) http.Handler {
		return middleware.OptionalAuth(userService, handler)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /api/products", productHandler.List)
	mux.HandleFunc("GET /api/products/price-histogram", productHandler.PriceHistogram)
	mux.HandleFunc("GET /api/products/{id}", productHandler.Get)
	mux.HandleFunc("GET /api/products/{id}/comments", commentHandler.List)
	mux.Handle("POST /api/products/{id}/comments", withAuth(commentHandler.Create))
	mux.Handle("POST /api/products", withAuth(productHandler.Create))
	mux.Handle("POST /api/uploads/images", withAuth(imageHandler.Upload))
	mux.HandleFunc("GET /api/uploads/images/{id}", imageHandler.Get)
	mux.Handle("POST /api/products/{id}/purchase", withAuth(purchaseHandler.Purchase))
	mux.Handle("POST /api/products/{id}/like", withAuth(productHandler.Like))
	mux.Handle("DELETE /api/products/{id}/like", withAuth(productHandler.Unlike))
	mux.Handle("GET /api/users/{id}", withOptionalAuth(publicProfileHandler.GetProfile))
	mux.Handle("POST /api/users/{id}/follow", withAuth(publicProfileHandler.Follow))
	mux.Handle("DELETE /api/users/{id}/follow", withAuth(publicProfileHandler.Unfollow))
	mux.HandleFunc("POST /api/auth/register", userHandler.Register)
	mux.HandleFunc("POST /api/auth/login", userHandler.Login)
	mux.Handle("GET /api/me/products", withAuth(productHandler.ListMine))
	mux.Handle("GET /api/me/purchases", withAuth(productHandler.ListPurchases))
	mux.Handle("GET /api/me/likes", withAuth(productHandler.ListLikes))
	mux.Handle("PUT /api/me/avatar", withAuth(userHandler.UpdateAvatar))
	mux.Handle("GET /api/me/address", withAuth(userHandler.GetShippingAddress))
	mux.Handle("PUT /api/me/address", withAuth(userHandler.SaveShippingAddress))
	mux.Handle("GET /api/me/preferences", withAuth(userHandler.GetPreferences))
	mux.Handle("PUT /api/me/preferences", withAuth(userHandler.UpdatePreferences))
	mux.Handle("POST /api/conversations", withAuth(messageHandler.CreateConversation))
	mux.Handle("GET /api/conversations", withAuth(messageHandler.ListConversations))
	mux.Handle("GET /api/conversations/{id}/messages", withAuth(messageHandler.ListMessages))
	mux.Handle("POST /api/conversations/{id}/messages", withAuth(messageHandler.SendMessage))
	mux.Handle("PUT /api/messages/{id}/reaction", withAuth(messageHandler.ToggleReaction))
	mux.Handle("POST /api/ai/description", withAuth(aiHandler.GenerateDescription))
	mux.Handle("POST /api/ai/listing-chat", withAuth(aiHandler.ListingChat))
	mux.Handle("POST /api/ai/moderate-product", withAuth(aiHandler.ModerateProduct))
	mux.HandleFunc("POST /api/ai/search", aiHandler.Search)
	mux.HandleFunc("POST /api/chat", aiHandler.SiteChat)
	return middleware.CORS(mux, frontendOrigin)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

rourter.goについて，先輩は次のように実装しています

https://github.com/Shinyanogit/hackathon-backend/blob/main/internal/server/server.go

package server

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/shinyyama/hackathon-backend/internal/ai"
	"github.com/shinyyama/hackathon-backend/internal/handler"
	appmw "github.com/shinyyama/hackathon-backend/internal/middleware"
	"github.com/shinyyama/hackathon-backend/internal/repository"
	"github.com/shinyyama/hackathon-backend/internal/service"
	"gorm.io/gorm"
)

type Server struct {
	e            *echo.Echo
	itemRepo     repository.ItemRepository
	convRepo     repository.ConversationRepository
	purchaseRepo repository.PurchaseRepository
	sha          string
	build        string
}

func New(db *gorm.DB, sha, buildTime string) *Server {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) (bool, error) {
			low := strings.ToLower(origin)
			if strings.HasPrefix(low, "http://localhost:") || strings.HasPrefix(low, "http://127.0.0.1:") ||
				strings.HasPrefix(low, "https://localhost:") || strings.HasPrefix(low, "https://127.0.0.1:") {
				return true, nil
			}
			u, err := url.Parse(origin)
			if err != nil {
				return false, nil
			}
			if u.Scheme != "http" && u.Scheme != "https" {
				return false, nil
			}
			host := u.Hostname()
			if strings.HasSuffix(host, "vercel.app") {
				return true, nil
			}
			return false, nil
		},
	}))

	itemRepo := repository.NewItemRepository(db)
	treeClient := ai.NewTreeCO2Client(nil)
	itemSvc := service.NewItemService(itemRepo, treeClient)
	itemHandler := handler.NewItemHandler(itemSvc)

	convRepo := repository.NewConversationRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	notificationSvc := service.NewNotificationService(notificationRepo)

	convSvc := service.NewConversationService(convRepo, itemRepo, notificationSvc)
	convHandler := handler.NewConversationHandler(convSvc, notificationSvc)

	purchaseRepo := repository.NewPurchaseRepository(db)
	revenueRepo := repository.NewUserRevenueRepository(db)
	treeRepo := repository.NewUserTreePointRepository(db)
	revenueSvc := service.NewRevenueService(revenueRepo)
	treeSvc := service.NewTreePointService(treeRepo)
	purchaseSvc := service.NewPurchaseService(purchaseRepo, itemRepo, convRepo, notificationSvc, revenueSvc, treeSvc)
	purchaseHandler := handler.NewPurchaseHandler(purchaseSvc, notificationSvc)
	revenueHandler := handler.NewRevenueHandler(revenueSvc)
	treePointHandler := handler.NewTreePointHandler(treeSvc)

	var storageClient *storage.Client
	if os.Getenv("STORAGE_BUCKET") != "" {
		if c, err := storage.NewClient(context.Background()); err != nil {
			e.Logger.Warnf("failed to init storage client: %v", err)
		} else {
			storageClient = c
		}
	}
	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	aiHandler := handler.NewAIHandler(
		itemRepo,
		convRepo,
		geminiAPIKey,
		ai.NewGeminiImageClient(geminiAPIKey, os.Getenv("GEMINI_IMAGE_MODEL"), nil),
		storageClient,
		os.Getenv("STORAGE_BUCKET"),
	)

	authMw, err := appmw.NewAuthMiddleware(context.Background())
	if err != nil {
		e.Logger.Fatalf("failed to init firebase auth: %v", err)
	}
	var userHandler *handler.UserHandler
	if authMw != nil && authMw.Client() != nil {
		userHandler = handler.NewUserHandler(authMw.Client(), authMw.EnvProjectID(), authMw.CredProjectID())
	}
	notificationHandler := handler.NewNotificationHandler(notificationSvc)

	e.GET("/healthz", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"ok":         "true",
			"git_sha":    sha,
			"build_time": buildTime,
		})
	})

	api := e.Group("/api")
	if authMw != nil {
		api.POST("/items", itemHandler.Create, authMw.RequireAuth)
		api.PUT("/items/:id", itemHandler.Update, authMw.RequireAuth)
		api.DELETE("/items/:id", itemHandler.Delete, authMw.RequireAuth)
		api.POST("/items/:id/estimate-co2", itemHandler.EstimateCO2, authMw.RequireAuth)
		api.POST("/items/estimate-co2-preview", itemHandler.EstimateCO2Preview, authMw.RequireAuth)
		api.GET("/me/revenue", revenueHandler.Get, authMw.RequireAuth)
		api.POST("/me/revenue/withdraw", revenueHandler.Withdraw, authMw.RequireAuth)
		api.GET("/me/tree-points", treePointHandler.Get, authMw.RequireAuth)
		api.POST("/me/tree-points/spend", treePointHandler.Spend, authMw.RequireAuth)
		api.GET("/me/items", itemHandler.ListMine, authMw.RequireAuth)
		api.GET("/me/purchases", purchaseHandler.ListMine, authMw.RequireAuth)
		api.GET("/me/sales", purchaseHandler.ListSales, authMw.RequireAuth)
		api.POST("/items/:id/conversations", convHandler.CreateFromItem, authMw.RequireAuth)
		api.POST("/items/:id/purchase", purchaseHandler.PurchaseItem, authMw.RequireAuth)
		api.GET("/items/:id/purchase", purchaseHandler.GetByItem, authMw.RequireAuth)
		api.POST("/items/:id/ask", aiHandler.AskItem, authMw.RequireAuth)
		api.GET("/items/:id/thread", convHandler.GetThread)
		api.POST("/items/:id/messages", convHandler.PostMessageToItem, authMw.RequireAuth)
		api.GET("/conversations", convHandler.List, authMw.RequireAuth)
		api.GET("/conversations/:id", convHandler.Get, authMw.RequireAuth)
		api.GET("/conversations/:id/messages", convHandler.ListMessages, authMw.RequireAuth)
		api.POST("/conversations/:id/messages", convHandler.CreateMessage, authMw.RequireAuth)
		api.DELETE("/conversations/:id/messages/:msgId", convHandler.DeleteMessage, authMw.RequireAuth)
		api.POST("/conversations/:id/read", convHandler.MarkRead, authMw.RequireAuth)
		api.POST("/purchases/:id/ship", purchaseHandler.MarkShipped, authMw.RequireAuth)
		api.POST("/purchases/:id/receive", purchaseHandler.MarkDelivered, authMw.RequireAuth)
		api.POST("/purchases/:id/cancel", purchaseHandler.Cancel, authMw.RequireAuth)
		api.POST("/ai/image-enhance", aiHandler.EnhanceImage, authMw.RequireAuth)
		api.GET("/me/notifications", notificationHandler.List, authMw.RequireAuth)
		api.POST("/me/notifications/read-all", notificationHandler.MarkAllRead, authMw.RequireAuth)
	} else {
		api.POST("/items", itemHandler.Create)
		api.PUT("/items/:id", itemHandler.Update)
		api.DELETE("/items/:id", itemHandler.Delete)
		api.POST("/items/:id/estimate-co2", itemHandler.EstimateCO2)
		api.POST("/items/estimate-co2-preview", itemHandler.EstimateCO2Preview)
		api.GET("/me/revenue", revenueHandler.Get)
		api.POST("/me/revenue/withdraw", revenueHandler.Withdraw)
		api.GET("/me/tree-points", treePointHandler.Get)
		api.POST("/me/tree-points/spend", treePointHandler.Spend)
		api.GET("/me/items", itemHandler.ListMine)
		api.GET("/me/purchases", purchaseHandler.ListMine)
		api.GET("/me/sales", purchaseHandler.ListSales)
		api.POST("/items/:id/conversations", convHandler.CreateFromItem)
		api.POST("/items/:id/purchase", purchaseHandler.PurchaseItem)
		api.GET("/items/:id/purchase", purchaseHandler.GetByItem)
		api.POST("/items/:id/ask", aiHandler.AskItem)
		api.GET("/items/:id/thread", convHandler.GetThread)
		api.POST("/items/:id/messages", convHandler.PostMessageToItem)
		api.GET("/conversations", convHandler.List)
		api.GET("/conversations/:id", convHandler.Get)
		api.GET("/conversations/:id/messages", convHandler.ListMessages)
		api.POST("/conversations/:id/messages", convHandler.CreateMessage)
		api.DELETE("/conversations/:id/messages/:msgId", convHandler.DeleteMessage)
		api.POST("/conversations/:id/read", convHandler.MarkRead)
		api.POST("/purchases/:id/ship", purchaseHandler.MarkShipped)
		api.POST("/purchases/:id/receive", purchaseHandler.MarkDelivered)
		api.POST("/purchases/:id/cancel", purchaseHandler.Cancel)
		api.POST("/ai/image-enhance", aiHandler.EnhanceImage)
		api.GET("/me/notifications", notificationHandler.List)
		api.POST("/me/notifications/read-all", notificationHandler.MarkAllRead)
	}
	api.GET("/items", itemHandler.List)
	api.GET("/items/:id", itemHandler.Get)
	if userHandler != nil {
		api.GET("/users/:uid/public", userHandler.GetPublic)
	}

	return &Server{e: e, itemRepo: itemRepo, convRepo: convRepo, purchaseRepo: purchaseRepo, sha: sha, build: buildTime}
}

func (s *Server) Start(addr string) error {
	return s.e.Start(addr)
}

func (s *Server) SetDB(db *gorm.DB) {
	if s.itemRepo != nil {
		s.itemRepo.SetDB(db)
	}
	if s.convRepo != nil {
		s.convRepo = repository.NewConversationRepository(db)
	}
	if s.purchaseRepo != nil {
		s.purchaseRepo = repository.NewPurchaseRepository(db)
	}
}

これを見習って，設計を変えていただけませんか？また，先輩はrepositoryについてもtype interfaceなどserviceの方と同じような処理を行なっており，これはcontrollerでも同様です．同じように実装していただけませんか？

package repository

import (
	"context"
	"errors"

	"github.com/shinyyama/hackathon-backend/internal/model"
	"gorm.io/gorm"
)

type ItemRepository interface {
	Create(ctx context.Context, item *model.Item) error
	FindByID(ctx context.Context, id uint64) (*model.Item, error)
	List(ctx context.Context, limit, offset int, categorySlug, query, sellerUID string) ([]model.Item, int64, error)
	FindByImageURL(ctx context.Context, imageURL string) (*model.Item, error)
	ListBySeller(ctx context.Context, sellerUID string) ([]model.Item, error)
	UpdateBySeller(ctx context.Context, id uint64, sellerUID string, fields map[string]interface{}) error
	UpdateStatus(ctx context.Context, id uint64, status model.ItemStatus) error
	DeleteBySeller(ctx context.Context, id uint64, sellerUID string) error
	UpdateCO2(ctx context.Context, id uint64, co2kg *float64) (int64, error)
	UpdateCO2Force(ctx context.Context, id uint64, co2kg *float64) (int64, error)
	SetDB(db *gorm.DB)
}

type itemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

func (r *itemRepository) Create(ctx context.Context, item *model.Item) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *itemRepository) FindByID(ctx context.Context, id uint64) (*model.Item, error) {
	var item model.Item
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *itemRepository) List(ctx context.Context, limit, offset int, categorySlug, query, sellerUID string) ([]model.Item, int64, error) {
	var (
		items []model.Item
		total int64
	)
	q := r.db.WithContext(ctx).Model(&model.Item{})
	q = q.Where("(status IS NULL OR status = ?)", model.ItemStatusListed)
	if categorySlug != "" {
		q = q.Where("category_slug = ?", categorySlug)
	}
	if sellerUID != "" {
		q = q.Where("seller_uid = ?", sellerUID)
	}
	if query != "" {
		like := "%" + query + "%"
		q = q.Where("title LIKE ? OR description LIKE ?", like, like)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *itemRepository) FindByImageURL(ctx context.Context, imageURL string) (*model.Item, error) {
	var item model.Item
	if err := r.db.WithContext(ctx).
		Where("image_url = ?", imageURL).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *itemRepository) SetDB(db *gorm.DB) {
	r.db = db
}

func (r *itemRepository) ListBySeller(ctx context.Context, sellerUID string) ([]model.Item, error) {
	var items []model.Item
	if err := r.db.WithContext(ctx).
		Where("seller_uid = ?", sellerUID).
		Order("id DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *itemRepository) UpdateBySeller(ctx context.Context, id uint64, sellerUID string, fields map[string]interface{}) error {
	res := r.db.WithContext(ctx).
		Model(&model.Item{}).
		Where("id = ? AND seller_uid = ?", id, sellerUID).
		Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *itemRepository) UpdateCO2Force(ctx context.Context, id uint64, co2kg *float64) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&model.Item{}).
		Where("id = ?", id).
		Update("co2_kg", co2kg)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return res.RowsAffected, nil
}

func (r *itemRepository) UpdateStatus(ctx context.Context, id uint64, status model.ItemStatus) error {
	res := r.db.WithContext(ctx).
		Model(&model.Item{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"status": status})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *itemRepository) DeleteBySeller(ctx context.Context, id uint64, sellerUID string) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND seller_uid = ?", id, sellerUID).
		Delete(&model.Item{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *itemRepository) UpdateCO2(ctx context.Context, id uint64, co2kg *float64) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&model.Item{}).
		Where("id = ? AND co2_kg IS NULL", id).
		Update("co2_kg", co2kg)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, gorm.ErrRecordNotFound
	}
	return res.RowsAffected, nil
}

---

package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/shinyyama/hackathon-backend/internal/model"
	"github.com/shinyyama/hackathon-backend/internal/service"
	"gorm.io/gorm"
)

type ConversationHandler struct {
	svc    service.ConversationService
	notify service.NotificationService
}

func NewConversationHandler(svc service.ConversationService, notify service.NotificationService) *ConversationHandler {
	return &ConversationHandler{svc: svc, notify: notify}
}

type ConversationResponse struct {
	ConversationID uint64 `json:"conversationId"`
	ItemID         uint64 `json:"itemId"`
	SellerUID      string `json:"sellerUid"`
	BuyerUID       string `json:"buyerUid"`
	HasUnread      bool   `json:"hasUnread,omitempty"`
}

type MessageRequest struct {
	Body          string  `json:"body"`
	SenderName    string  `json:"senderName"`
	SenderIconUrl *string `json:"senderIconUrl"`
}

type DeleteMessageRequest struct {
	MessageID uint64 `json:"messageId"`
}

func (h *ConversationHandler) CreateFromItem(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	itemIDParam := c.Param("id")
	itemID, err := strconv.ParseUint(itemIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid item id"))
	}
	cv, err := h.svc.CreateOrGet(c.Request().Context(), itemID, uid)
	if err != nil {
		if err == service.ErrNotFound {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "item not found"))
		}
		if err.Error() == "cannot chat with yourself" {
			return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", err.Error()))
		}
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", err.Error()))
	}
	return c.JSON(http.StatusOK, ConversationResponse{
		ConversationID: cv.ID,
		ItemID:         cv.ItemID,
		SellerUID:      cv.SellerUID,
		BuyerUID:       cv.BuyerUID,
	})
}

func (h *ConversationHandler) List(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convs, err := h.svc.ListByUser(c.Request().Context(), uid)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to fetch conversations"))
	}
	resp := make([]ConversationResponse, 0, len(convs))
	unread := 0
	for _, cv := range convs {
		if cv.HasUnread {
			unread++
		}
		resp = append(resp, ConversationResponse{
			ConversationID: cv.ID,
			ItemID:         cv.ItemID,
			SellerUID:      cv.SellerUID,
			BuyerUID:       cv.BuyerUID,
			HasUnread:      cv.HasUnread,
		})
	}
	c.Logger().Infof("list conversations uid=%s count=%d unread=%d", uid, len(resp), unread)
	return c.JSON(http.StatusOK, resp)
}

func (h *ConversationHandler) Get(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convIDParam := c.Param("id")
	convID, err := strconv.ParseUint(convIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid conversation id"))
	}
	cv, err := h.svc.Get(c.Request().Context(), convID, uid)
	if err != nil {
		if err == service.ErrNotFound {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "conversation not found"))
		}
		if err.Error() == "forbidden" {
			return c.JSON(http.StatusForbidden, NewErrorResponse("forbidden", "not a participant"))
		}
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to fetch conversation"))
	}
	if h.notify != nil {
		_ = h.notify.MarkByConversation(c.Request().Context(), uid, convID)
	}
	return c.JSON(http.StatusOK, ConversationResponse{
		ConversationID: cv.ID,
		ItemID:         cv.ItemID,
		SellerUID:      cv.SellerUID,
		BuyerUID:       cv.BuyerUID,
	})
}

func (h *ConversationHandler) MarkRead(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convIDParam := c.Param("id")
	convID, err := strconv.ParseUint(convIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid conversation id"))
	}
	if err := h.svc.MarkRead(c.Request().Context(), convID, uid); err != nil {
		c.Logger().Warnf("mark read failed uid=%s conv=%d err=%v", uid, convID, err)
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to mark read"))
	}
	c.Logger().Infof("mark read ok uid=%s conv=%d", uid, convID)
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ConversationHandler) ListMessages(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convIDParam := c.Param("id")
	convID, err := strconv.ParseUint(convIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid conversation id"))
	}
	msgs, err := h.svc.ListMessages(c.Request().Context(), convID, uid)
	if err != nil {
		if err == service.ErrNotFound {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "conversation not found"))
		}
		if err.Error() == "forbidden" {
			return c.JSON(http.StatusForbidden, NewErrorResponse("forbidden", "not a participant"))
		}
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to fetch messages"))
	}
	if h.notify != nil {
		_ = h.notify.MarkByConversation(c.Request().Context(), uid, convID)
	}
	return c.JSON(http.StatusOK, msgs)
}

func (h *ConversationHandler) CreateMessage(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convIDParam := c.Param("id")
	convID, err := strconv.ParseUint(convIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid conversation id"))
	}
	var req MessageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid json"))
	}
	if err := h.svc.CreateMessage(c.Request().Context(), convID, uid, req.Body, req.SenderName, req.SenderIconUrl); err != nil {
		if err == service.ErrNotFound {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "conversation not found"))
		}
		if err.Error() == "forbidden" {
			return c.JSON(http.StatusForbidden, NewErrorResponse("forbidden", "not a participant"))
		}
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", err.Error()))
	}
	return c.JSON(http.StatusCreated, map[string]string{"status": "ok"})
}

func (h *ConversationHandler) DeleteMessage(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	convIDParam := c.Param("id")
	msgIDParam := c.Param("msgId")
	convID, err := strconv.ParseUint(convIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid conversation id"))
	}
	msgID, err := strconv.ParseUint(msgIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid message id"))
	}
	if err := h.svc.DeleteMessage(c.Request().Context(), convID, msgID, uid); err != nil {
		if err == service.ErrNotFound || err.Error() == gorm.ErrRecordNotFound.Error() {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "message not found"))
		}
		if err.Error() == "forbidden" {
			return c.JSON(http.StatusForbidden, NewErrorResponse("forbidden", "not allowed"))
		}
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to delete message"))
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

type ThreadResponse struct {
	ConversationID *uint64         `json:"conversationId"`
	Messages       []ThreadMessage `json:"messages"`
}

type ThreadMessage struct {
	ID              uint64  `json:"id"`
	ConversationID  uint64  `json:"conversationId"`
	SenderUID       string  `json:"senderUid"`
	SenderName      string  `json:"senderName"`
	SenderIconURL   *string `json:"senderIconUrl,omitempty"`
	ParentMessageID *uint64 `json:"parentMessageId,omitempty"`
	Depth           int     `json:"depth"`
	Body            string  `json:"body"`
	CreatedAt       string  `json:"createdAt"`
}

type PostMessageRequest struct {
	Text            string  `json:"text"`
	ParentMessageID *uint64 `json:"parentMessageId"`
	SenderName      string  `json:"senderName"`
	SenderIconURL   *string `json:"senderIconUrl"`
}

func toThreadMessage(m model.Message) ThreadMessage {
	return ThreadMessage{
		ID:              m.ID,
		ConversationID:  m.ConversationID,
		SenderUID:       m.SenderUID,
		SenderName:      m.SenderName,
		SenderIconURL:   m.SenderIconURL,
		ParentMessageID: m.ParentMessageID,
		Depth:           m.Depth,
		Body:            m.Body,
		CreatedAt:       m.CreatedAt.Format(time.RFC3339),
	}
}

func (h *ConversationHandler) GetThread(c echo.Context) error {
	itemIDParam := c.Param("id")
	itemID, err := strconv.ParseUint(itemIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid item id"))
	}
	cv, msgs, err := h.svc.ThreadByItem(c.Request().Context(), itemID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to fetch thread"))
	}
	resp := ThreadResponse{
		ConversationID: nil,
		Messages:       make([]ThreadMessage, 0, len(msgs)),
	}
	if cv != nil {
		id := cv.ID
		resp.ConversationID = &id
	}
	for _, m := range msgs {
		resp.Messages = append(resp.Messages, toThreadMessage(m))
	}
	return c.JSON(http.StatusOK, resp)
}

func (h *ConversationHandler) PostMessageToItem(c echo.Context) error {
	uid, _ := c.Get("uid").(string)
	if uid == "" {
		return c.JSON(http.StatusUnauthorized, NewErrorResponse("unauthorized", "missing uid"))
	}
	itemIDParam := c.Param("id")
	itemID, err := strconv.ParseUint(itemIDParam, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid item id"))
	}
	var req PostMessageRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", "invalid json"))
	}
	msg, cv, err := h.svc.PostMessageToItem(c.Request().Context(), itemID, uid, req.Text, req.SenderName, req.SenderIconURL, req.ParentMessageID)
	if err != nil {
		switch err.Error() {
		case "seller cannot create root message":
			return c.JSON(http.StatusForbidden, NewErrorResponse("forbidden", err.Error()))
		case "depth exceeded", "parent not found", "parent not in conversation", "text is required":
			return c.JSON(http.StatusBadRequest, NewErrorResponse("bad_request", err.Error()))
		}
		if err == service.ErrNotFound {
			return c.JSON(http.StatusNotFound, NewErrorResponse("not_found", "item not found"))
		}
		return c.JSON(http.StatusInternalServerError, NewErrorResponse("internal_error", "failed to post message"))
	}
	resp := toThreadMessage(*msg)
	return c.JSON(http.StatusCreated, map[string]interface{}{
		"conversationId": cv.ID,
		"message":        resp,
	})
}


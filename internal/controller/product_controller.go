package controller

import (
	"net/http"

	"uttc/hackathon/internal/middleware"
	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

type ProductHandler struct {
	productService usecase.ProductService
}

func NewProductHandler(productService usecase.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.productService.ListProductsUsecase(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) PriceHistogram(w http.ResponseWriter, r *http.Request) {
	histogram, err := h.productService.GetPriceHistogramUsecase(
		r.Context(),
		r.URL.Query().Get("category"),
		r.URL.Query().Get("subcategory"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, histogram)
}

func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	item, err := h.productService.GetProductUsecase(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *ProductHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	items, err := h.productService.ListMyProductsUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) ListPurchases(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	items, err := h.productService.ListMyPurchasesUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) ListLikes(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	items, err := h.productService.ListMyLikesUsecase(r.Context(), user.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *ProductHandler) Like(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	status, err := h.productService.LikeProductUsecase(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *ProductHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	status, err := h.productService.UnlikeProductUsecase(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	seller, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	var item model.Product
	if !decodeJSON(w, r, &item) {
		return
	}
	item, err := h.productService.CreateProductUsecase(r.Context(), itemForSeller(item, seller))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

type PurchaseHandler struct {
	purchaseService usecase.PurchaseService
}

func NewPurchaseHandler(purchaseService usecase.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{purchaseService: purchaseService}
}

func (h *PurchaseHandler) Purchase(w http.ResponseWriter, r *http.Request) {
	buyer, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeServiceError(w, model.ErrUnauthorized)
		return
	}
	item, err := h.purchaseService.PurchaseProductUsecase(r.Context(), r.PathValue("id"), buyer.ID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func itemForSeller(item model.Product, seller model.User) model.Product {
	item.SellerID = seller.ID
	item.SellerUsername = seller.Username
	return item
}

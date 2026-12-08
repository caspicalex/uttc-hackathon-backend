package controller

import (
	"database/sql"
	"net/http"

	"uttc/hackathon/internal/model"
	"uttc/hackathon/internal/usecase"
)

func ListProductsController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		items, err := usecase.ListProductsUsecase(db)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})
}

func GetProductController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		item, err := usecase.GetProductUsecase(db, r.PathValue("id"))
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	})
}

func ListMyProductsController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		items, err := usecase.ListMyProductsUsecase(db, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})
}

func ListMyPurchasesController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		items, err := usecase.ListMyPurchasesUsecase(db, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	})
}

func CreateProductController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seller, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		var item model.Product
		if !decodeJSON(w, r, &item) {
			return
		}
		item, err = usecase.CreateProductUsecase(db, itemForSeller(item, seller))
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	})
}

func PurchaseProductController(db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buyer, err := authenticate(db, r)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		item, err := usecase.PurchaseProductUsecase(db, r.PathValue("id"), buyer.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	})
}

func itemForSeller(item model.Product, seller model.User) model.Product {
	item.SellerID = seller.ID
	item.SellerUsername = seller.Username
	return item
}

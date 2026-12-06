package controller

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"uttc/db/model"
	"uttc/db/usecase"
	"uttc/db/controller/response"
)

type UserResForHTTPGet struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}


func SearchUserController(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := model.User{
			Name: r.URL.Query().Get("name"),
		}

		// 入力にエラーがある場合
		if user.Name == "" {
			log.Println("fail: name is empty")
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// その後の処理
		users, err := usecase.SearchUserUsecase(db, user)
		if err != nil {
			response.WriteResponse(w, err, "fail: SearchUserUsecase",
				http.StatusInternalServerError,
			)
			return
		}

		res := make([]UserResForHTTPGet, 0)
		for _, user := range users {
			res = append(res, UserResForHTTPGet{
				ID:   user.ID,
				Name: user.Name,
				Age:  user.Age,
			})
		}

		bytes, err := json.Marshal(res)
		response.WriteResponse(w, err, "fail: json.Marshal", http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		w.Write(bytes)
	}
}

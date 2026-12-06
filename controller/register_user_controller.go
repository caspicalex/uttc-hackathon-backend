package controller

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"

	"uttc/db/model"
	"uttc/db/usecase"
	"uttc/db/controller/response"
)

type UserReqForHTTPPost struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserResForHTTPPost struct {
	ID string `json:"id"`
}


func RegisterUserController(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		response.WriteResponse(w, err, "fail: io.ReadAll", http.StatusBadRequest)

		var req UserReqForHTTPPost
		err = json.Unmarshal(body, &req)
		response.WriteResponse(w, err, "fail: json.Unmarshal", http.StatusBadRequest)

		user := model.User{
			Name: req.Name,
			Age:  req.Age,
		}
		id, err := usecase.RegisterUserUsecase(db, user)
		response.WriteResponse(w, err, "fail: RegisterUserUsecase", http.StatusBadRequest)

		res := UserResForHTTPPost{
			ID: id,
		}
		bytes, err := json.Marshal(res)
		response.WriteResponse(w, err, "fail: json.Marshal", http.StatusInternalServerError)
		w.Header().Set("Content-Type", "application/json")
		w.Write(bytes)
	}
}

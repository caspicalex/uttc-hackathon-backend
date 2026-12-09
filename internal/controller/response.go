package controller

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"uttc/hackathon/internal/model"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "リクエスト形式が正しくありません")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "リクエスト本文には1つのJSONオブジェクトを指定してください")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvalid):
		writeError(w, http.StatusBadRequest, "入力内容を確認してください")
	case errors.Is(err, model.ErrNotFound):
		writeError(w, http.StatusNotFound, "対象が見つかりません")
	case errors.Is(err, model.ErrConflict):
		writeError(w, http.StatusConflict, "この操作は実行できません")
	case errors.Is(err, model.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "ログインが必要です")
	case errors.Is(err, model.ErrForbidden):
		writeError(w, http.StatusForbidden, "この操作を行う権限がありません")
	case errors.Is(err, model.ErrPayloadTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "画像の容量が上限を超えています")
	case errors.Is(err, model.ErrUnavailable):
		writeError(w, http.StatusServiceUnavailable, "画像保存先が未設定です。バックエンドにGCS_BUCKETを設定してください")
	case errors.Is(err, model.ErrUpstream):
		log.Printf("upstream service failed: %v", err)
		writeError(w, http.StatusBadGateway, "外部サービスの処理に失敗しました")
	default:
		log.Printf("API request failed: %v", err)
		writeError(w, http.StatusInternalServerError, "サーバー内部でエラーが発生しました")
	}
}

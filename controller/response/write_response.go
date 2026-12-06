package response

import (
	"log"
	"net/http"
)

func WriteResponse(w http.ResponseWriter, err error, message string, statusCode int) {
	if err != nil {
		log.Printf("%s, %v\n", message, err)
		w.WriteHeader(statusCode)
		return
	}
}

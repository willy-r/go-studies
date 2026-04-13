package responses

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func JsonResponse(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Fatal(err)
		}
	}

}

func JsonErrorResponse(w http.ResponseWriter, statusCode int, err error) {
	JsonResponse(w, statusCode, ErrorResponse{
		Error: err.Error(),
	})
}

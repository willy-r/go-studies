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

	if statusCode != http.StatusNoContent {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Fatal(err)
		}
	}
}

func HandleStatusCodeError(w http.ResponseWriter, r *http.Response) {
	var err ErrorResponse
	json.NewDecoder(r.Body).Decode(&err)
	JsonResponse(w, r.StatusCode, err)
}

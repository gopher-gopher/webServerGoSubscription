package http_server

import (
	"encoding/json"
	"net/http"
	"webServerGoSubscription/internal/models"
)

type Response struct {
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
	Errors bool        `json:"errors"`
}

type SumResponse struct {
	TotalPrice float64 `json:"total_price"`
}
type ListSubscriptions struct {
	List []models.Subscription `json:"list"`
}

func httpOk(w http.ResponseWriter, text string) http.ResponseWriter {
	resp := Response{Result: text, Errors: false}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
	return w
}

func httpError(w http.ResponseWriter, err string) http.ResponseWriter {
	resp := Response{Result: err, Errors: true}
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(resp)
	return w
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			http.Error(w, "failed to encode JSON", http.StatusInternalServerError)
		}
	}
}

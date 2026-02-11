package handlers

import (
	"encoding/json"
	"net/http"
)

func HandlePing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]string{
		"message": "pong",
	}

	_ = json.NewEncoder(w).Encode(response)
}

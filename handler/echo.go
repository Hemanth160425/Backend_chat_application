package handlers

import (
	"encoding/json"
	"net/http"
)

func EchoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body map[string]interface{}
	json.NewDecoder(r.Body).Decode(&body)

	json.NewEncoder(w).Encode(body)
}

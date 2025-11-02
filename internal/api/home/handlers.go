package home

import (
	"encoding/json"
	"net/http"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	response := IndexService(name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

package api

import (
	"encoding/json"
	"net/http"
)

// writeJSON сериализует данные в JSON и записывает их в HTTP-ответ.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

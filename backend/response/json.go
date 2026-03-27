package response

import (
	"encoding/json"
	"net/http"
	"time"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	// Simulate processing time
	time.Sleep(100 * time.Millisecond)

	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "max-age=0, no-store")
	}
	w.WriteHeader(status)
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			http.Error(w, "Failed to marshal JSON", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(jsonData)
	}
}

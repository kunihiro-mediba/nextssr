package handler

import (
	"net/http"
	"time"

	"nextssr/backend/response"
)

func NewNow() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.Header().Set("Cache-Control", "s-maxage=60, max-age=60, public, immutable")
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"now": time.Now().Format(time.RFC3339),
		})
	}
}

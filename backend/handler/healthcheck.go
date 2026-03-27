package handler

import (
	"net/http"
	"time"

	"nextssr/backend/response"
)

func NewHealthCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Second)
		response.WriteJSON(w, http.StatusOK, map[string]any{
			"message": "Hello, World!",
		})
	}
}

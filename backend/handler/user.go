package handler

import (
	"net/http"

	"nextssr/backend/model"
	"nextssr/backend/response"
)

func NewUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "max-age=10, private")
		response.WriteJSON(w, http.StatusOK, model.User{
			ID:   "1234",
			Name: "John Doe",
		})
	}
}

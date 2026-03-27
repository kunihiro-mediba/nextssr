package handler

import (
	"fmt"
	"net/http"

	"nextssr/backend/model"
	"nextssr/backend/response"
)

func NewRecommend() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := make([]model.Recommend, 0)
		for i := 0; i < 20; i++ {
			data = append(data, model.Recommend{
				Image: "https://placehold.jp/3d4070/ffffff/80x80.png",
				Title: fmt.Sprintf("おすすめ記事%04d", i),
				URL:   fmt.Sprintf("https://example.com/#recommend%04d", i),
			})
		}
		w.Header().Set("Cache-Control", "s-maxage=60, max-age=60, public, immutable")
		response.WriteJSON(w, http.StatusOK, data)
	}
}

package handler

import (
	"fmt"
	"net/http"

	"nextssr/backend/model"
	"nextssr/backend/response"
)

func NewBanner() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := make([]model.Banner, 0)
		for i := 0; i < 10; i++ {
			data = append(data, model.Banner{
				Image: "https://placehold.jp/3d4070/ffffff/320x160.png",
				Alt:   fmt.Sprintf("〇〇〇〇〇〇キャンペーン%04d", i),
				URL:   fmt.Sprintf("https://example.com/#campaign%04d", i),
			})
		}
		w.Header().Set("Cache-Control", "s-maxage=60, max-age=60, public, immutable")
		response.WriteJSON(w, http.StatusOK, data)
	}
}

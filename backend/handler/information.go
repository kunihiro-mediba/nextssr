package handler

import (
	"fmt"
	"net/http"

	"nextssr/backend/model"
	"nextssr/backend/response"
)

func NewInformation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "s-maxage=60, max-age=60, public, immutable")
		data := []model.InformationListItem{
			{ID: "1", Title: "推奨端末変更のお知らせ"},
			{ID: "2", Title: "メンテナンスのお知らせ"},
		}
		response.WriteJSON(w, http.StatusOK, data)
	}
}

func NewInformationDetail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		w.Header().Set("Cache-Control", "s-maxage=60, max-age=60, public, immutable")
		response.WriteJSON(w, http.StatusOK, &model.InformationDetail{
			ID:    id,
			Title: fmt.Sprintf("お知らせ %s", id),
			Body: `
お知らせ本文1行目
お知らせ本文2行目

お知らせ本文3行目
お知らせ本文4行目
`,
		})
	}
}

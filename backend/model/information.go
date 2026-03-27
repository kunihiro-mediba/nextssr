package model

type InformationListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type InformationDetail struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

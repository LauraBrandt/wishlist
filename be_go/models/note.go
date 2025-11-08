package models

type Note struct {
	ListID   int    `json:"list_id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Text     string `json:"text"`
}

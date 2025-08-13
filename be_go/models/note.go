package models

type Note struct {
	ListId   int    `json:"list_id"`
	UserId   string `json:"user_id"`
	UserName string `json:"user_name"`
	Text     string `json:"text"`
}

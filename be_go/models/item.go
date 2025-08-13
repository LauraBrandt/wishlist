package models

type Item struct {
	ListId      int    `json:"list_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsBought    bool   `json:"is_bought"`
}

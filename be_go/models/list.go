package models

type List struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	OwnerId      string  `json:"owner_id"`
	OwnerCanView bool    `json:"owner_can_view"`
	Items        []*Item `json:"items"`
	Notes        []*Note `json:"notes"`
}

func GetLists() ([]List, error) {
	// TODO
	var lists []List
	return lists, nil
}

func CreateLists(lists []*List) ([]List, error) {
	// TODO
	newLists := make([]List, len(lists))
	return newLists, nil
}

func UpdateList(listID int, updatedList *List) List {
	// TODO
	return List{}
}

func DeleteList(listID int) error {
	// TODO
	return nil
}

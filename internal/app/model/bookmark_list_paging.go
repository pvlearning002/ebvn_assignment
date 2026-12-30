package model

type BookmarkListPaging struct {
	Bookmarks []*Bookmark `json:"bookmarks"`
	Count     int64       `json:"count"`
}

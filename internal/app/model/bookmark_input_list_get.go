package model

type BookmarkInputListGet struct {
	Page   int    `form:"page" binding:"gt=0"`
	Limit  int    `form:"limit" binding:"gt=0,lte=50"`
	Search string `form:"search"`
}

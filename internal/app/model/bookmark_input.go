package model

type BookmarkInput struct {
	Description string `json:"description" binding:"required,lte=2560"`
	Url         string `json:"url" binding:"required,url"`
}

package model

import (
	gorm "gorm.io/gorm"
)

type Bookmark struct {
	BaseDBColumns
	Description string `json:"description" gorm:"column:description;not null"`
	Url         string `json:"url" gorm:"column:url;not null;uniqueIndex:bookmarks_user_id_url_key"`
	Code        string `json:"code" gorm:"column:code;not null"`
	UserId      int    `json:"user_id" gorm:"column:user_id;not null;uniqueIndex:bookmarks_user_id_url_key"`
}

func (self *Bookmark) BeforeCreate(tx *gorm.DB) error {
	if err := self.EnsureID(); err != nil {
		return err
	}
	return nil
}

func (self *Bookmark) BeforeUpdate(tx *gorm.DB) error {
	return nil
}

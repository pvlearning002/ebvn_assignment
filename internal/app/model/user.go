package model

import (
	gorm "gorm.io/gorm"
)

type User struct {
	BaseDBColumns
	Username string `json:"username" gorm:"column:username; unique"`
	Password string `json:"-" gorm:"column:password"`
	Email    string `json:"email" gorm:"column:email; unique"`
	FName    string `json:"first_name" gorm:"column:first_name"`
	MName    string `json:"middle_name" gorm:"column:middle_name"`
	LName    string `json:"last_name" gorm:"column:last_name"`
}

func (self *User) BeforeCreate(tx *gorm.DB) error {
	if err := self.EnsureID(); err != nil {
		return err
	}
	err := self.BaseDBColumns.ValidateUnique(tx, &User{}, "username", self.Username)
	if err != nil {
		return err
	}
	err = self.BaseDBColumns.ValidateUnique(tx, &User{}, "email", self.Email)
	if err != nil {
		return err
	}
	return nil
}

func (self *User) BeforeUpdate(tx *gorm.DB) error {
	err := self.BaseDBColumns.ValidateUnique(tx, &User{}, "username", self.Username)
	if err != nil {
		return err
	}
	err = self.BaseDBColumns.ValidateUnique(tx, &User{}, "email", self.Email)
	if err != nil {
		return err
	}
	return nil
}

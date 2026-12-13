package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
	gorm "gorm.io/gorm"
)

type User struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid; primaryKey; column:id"`
	OrderNo   int       `json:"order_no" gorm:"autoIncrement; sequence:order_no_seq; sequence_start:1; sequence_increment:1; column:order_no"`
	Username  string    `json:"username" gorm:"column:username; unique"`
	Password  string    `json:"-" gorm:"column:password"`
	Email     string    `json:"email" gorm:"column:email; unique"`
	FName     string    `json:"first_name" gorm:"column:first_name"`
	MName     string    `json:"middle_name" gorm:"column:middle_name"`
	LName     string    `json:"last_name" gorm:"column:last_name"`
	IsDeleted bool      `json:"is_deleted"`
	InsAt     string    `json:"inserted_at"`
	InsBy     int64     `json:"inserted_by"`
	UpdAt     string    `json:"updated_at"`
	UpdBy     int64     `json:"updated_by"`
}

func (self *User) ValidateUnique(tx *gorm.DB, field string, value string) error {
	var count int64
	if err := tx.Model(&User{}).
		Where(field+" = ?", value).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New(field + " already exists")
	}
	return nil
}

func (self *User) BeforeCreate(tx *gorm.DB) error {
	if self.ID == uuid.Nil {
		self.ID = uuid.New()
	}
	err := self.ValidateUnique(tx, "username", self.Username)
	if err != nil {
		return err
	}
	err = self.ValidateUnique(tx, "email", self.Email)
	if err != nil {
		return err
	}
	return nil
}

func (self *User) BeforeUpdate(tx *gorm.DB) error {
	err := self.ValidateUnique(tx, "username", self.Username)
	if err != nil {
		return err
	}
	err = self.ValidateUnique(tx, "email", self.Email)
	if err != nil {
		return err
	}
	return nil
}

func (self *User) GetExecUserId(execUserId ...int) int {
	if len(execUserId) > 0 {
		return execUserId[0]
	}
	return 1
}

func (self *User) SetTraceInfoInserted(execUser ...int) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	updUser := self.GetExecUserId(execUser...)
	self.IsDeleted = false
	self.InsAt = now
	self.InsBy = int64(updUser)
	self.UpdAt = now
	self.UpdBy = int64(updUser)
	return nil
}

func (self *User) SetTraceInfoUpdated(execUser ...int) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	updUser := self.GetExecUserId(execUser...)
	self.UpdAt = now
	self.UpdBy = int64(updUser)
	return nil
}

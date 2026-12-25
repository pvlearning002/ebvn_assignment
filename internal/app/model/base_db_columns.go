package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var newUUIDV7 = uuid.NewV7

func (self *BaseDBColumns) ValidateUnique(tx *gorm.DB, model interface{}, field string, value string) error {
	var count int64
	if err := tx.Model(model).
		Where(field+" = ?", value).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New(field + " already exists")
	}
	return nil
}

type BaseDBColumns struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid; primaryKey; column:id; not null"`
	OrderNo   int       `json:"order_no" gorm:"autoIncrement; sequence:order_no_seq; sequence_start:1; sequence_increment:1; column:order_no; not null"`
	IsDeleted bool      `json:"is_deleted" gorm:"column:is_deleted; not null; default:false"`
	InsAt     time.Time `json:"inserted_at" gorm:"column:ins_at; type:timestamptz; not null; default:CURRENT_TIMESTAMP"`
	InsBy     int64     `json:"inserted_by" gorm:"column:ins_by; not null; default:1"`
	UpdAt     time.Time `json:"updated_at" gorm:"column:upd_at; type:timestamptz; not null; default:CURRENT_TIMESTAMP"`
	UpdBy     int64     `json:"updated_by" gorm:"column:upd_by; not null; default:1"`
}

func (self *BaseDBColumns) EnsureID() error {
	if self.ID == uuid.Nil {
		id, err := newUUIDV7()
		if err != nil {
			return err
		}
		self.ID = id
	}
	return nil
}

func (self *BaseDBColumns) GetExecUserId(execUserId ...int) int {
	if len(execUserId) > 0 {
		return execUserId[0]
	}
	return 1
}

func (self *BaseDBColumns) SetTraceInfoInserted(execUser ...int) error {
	if err := self.EnsureID(); err != nil {
		return err
	}
	now := time.Now().UTC()
	updUser := self.GetExecUserId(execUser...)
	self.IsDeleted = false
	self.InsAt = now
	self.InsBy = int64(updUser)
	self.UpdAt = now
	self.UpdBy = int64(updUser)
	return nil
}

func (self *BaseDBColumns) SetTraceInfoUpdated(execUser ...int) error {
	now := time.Now().UTC()
	updUser := self.GetExecUserId(execUser...)
	self.UpdAt = now
	self.UpdBy = int64(updUser)
	return nil
}

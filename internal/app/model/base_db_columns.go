package model

import (
	"time"

	"github.com/google/uuid"
)

var newUUIDV7 = uuid.NewV7

type BaseDBColumns struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid; primaryKey; column:id; not null"`
	OrderNo   int       `json:"order_no" gorm:"autoIncrement; sequence:order_no_seq; sequence_start:1; sequence_increment:1; column:order_no; not null"`
	IsDeleted bool      `json:"is_deleted" gorm:"column:is_deleted; not null; default:false"`
	InsAt     time.Time `json:"inserted_at" gorm:"column:ins_at; type:timestamptz; not null; default:CURRENT_TIMESTAMP"`
	InsBy     int64     `json:"inserted_by" gorm:"column:ins_by; not null; default:1"`
	UpdAt     time.Time `json:"updated_at" gorm:"column:upd_at; type:timestamptz; not null; default:CURRENT_TIMESTAMP"`
	UpdBy     int64     `json:"updated_by" gorm:"column:upd_by; not null; default:1"`
}

func (b *BaseDBColumns) EnsureID() error {
	if b.ID == uuid.Nil {
		id, err := newUUIDV7()
		if err != nil {
			return err
		}
		b.ID = id
	}
	return nil
}

func (b *BaseDBColumns) GetExecUserId(execUserId ...int) int {
	if len(execUserId) > 0 {
		return execUserId[0]
	}
	return 1
}

func (b *BaseDBColumns) SetTraceInfoInserted(execUser ...int) error {
	if err := b.EnsureID(); err != nil {
		return err
	}
	now := time.Now().UTC()
	updUser := b.GetExecUserId(execUser...)
	b.IsDeleted = false
	b.InsAt = now
	b.InsBy = int64(updUser)
	b.UpdAt = now
	b.UpdBy = int64(updUser)
	return nil
}

func (b *BaseDBColumns) SetTraceInfoUpdated(execUser ...int) error {
	now := time.Now().UTC()
	updUser := b.GetExecUserId(execUser...)
	b.UpdAt = now
	b.UpdBy = int64(updUser)
	return nil
}

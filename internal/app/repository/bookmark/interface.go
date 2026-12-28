package repository_bookmark

import (
	"github.com/google/uuid"
	model "github.com/pvlearning002/ebvn_assignment/internal/app/model"
)

type BookmarkRepository interface {
	CreateBookmark(user *model.Bookmark, execUser ...int) (*model.Bookmark, error)
	GetBookmarkByID(id uuid.UUID) (*model.Bookmark, error)
	GetBookmarkByOrderNo(orderNo int) (*model.Bookmark, error)
	UpdateBookmark(bookmark *model.Bookmark, execUser ...int) error
	DeleteBookmark(id uuid.UUID, execUser ...int) error
	DeleteBookmarkHard(id uuid.UUID, execUser ...int) error
}

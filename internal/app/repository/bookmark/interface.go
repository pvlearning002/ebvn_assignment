package repository_bookmark

import (
	"context"

	"github.com/google/uuid"
	model "github.com/pvlearning002/ebvn_assignment/internal/app/model"
)

type BookmarkRepository interface {
	CreateBookmark(ctx context.Context, bookmark *model.Bookmark, execUser ...int) (*model.Bookmark, error)
	GetBookmarkByID(id uuid.UUID) (*model.Bookmark, error)
	GetBookmarkByOrderNo(orderNo int) (*model.Bookmark, error)
	UpdateBookmark(bookmark *model.Bookmark, execUser ...int) error
	DeleteBookmark(id uuid.UUID, execUser ...int) error
	DeleteBookmarkByOrderNo(orderNo int, execUser ...int) error
	DeleteBookmarkHard(id uuid.UUID, execUser ...int) error
	DeleteBookmarkHardByOrderNo(orderNo int, execUser ...int) error
	GetBookmarkPaging(ctx context.Context, userOrder int, paging *model.PagingInfo) ([]*model.Bookmark, error)
	GetBookmarkCount(ctx context.Context, userOrder int) (int64, error)
}

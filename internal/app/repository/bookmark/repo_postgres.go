package repository_bookmark

import (
	"context"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"gorm.io/gorm"
)

type BookmarkRepositoryPostgresImpl struct {
	db          *gorm.DB
	postgresDB  utils.PostgresClientUtils
	logger      *utils.LoggerUtils
	stringUtils utils.StringUtils
	configError *config.ConfigError
}

func NewBookmarkRepositoryPostgres(postgresDB utils.PostgresClientUtils, logger *utils.LoggerUtils, stringUtils utils.StringUtils, configError *config.ConfigError) BookmarkRepository {
	db, _ := postgresDB.GetDB()
	return &BookmarkRepositoryPostgresImpl{
		db:          db,
		postgresDB:  postgresDB,
		logger:      logger,
		stringUtils: stringUtils,
		configError: configError,
	}
}

func (self *BookmarkRepositoryPostgresImpl) CreateBookmark(ctx context.Context, bookmark *model.Bookmark, execUser ...int) (*model.Bookmark, error) {
	bookmark.SetTraceInfoInserted(execUser...)
	if err := self.db.WithContext(ctx).Create(bookmark).Error; err != nil {
		return nil, err
	}
	return bookmark, nil
}

func (self *BookmarkRepositoryPostgresImpl) GetBookmarkByID(id uuid.UUID) (*model.Bookmark, error) {
	var bookmark model.Bookmark
	if err := self.db.Where("id = ? AND is_deleted = ?", id, false).First(&bookmark).Error; err != nil {
		return nil, err
	}
	return &bookmark, nil
}

func (self *BookmarkRepositoryPostgresImpl) GetBookmarkByOrderNo(orderNo int) (*model.Bookmark, error) {
	var bookmark model.Bookmark
	if err := self.db.Where("order_no = ? AND is_deleted = ?", orderNo, false).First(&bookmark).Error; err != nil {
		return nil, err
	}
	return &bookmark, nil
}

func (self *BookmarkRepositoryPostgresImpl) UpdateBookmark(bookmark *model.Bookmark, execUser ...int) error {
	bookmark.SetTraceInfoUpdated(execUser...)
	return self.db.Save(bookmark).Error
}

func (self *BookmarkRepositoryPostgresImpl) DeleteBookmark(id uuid.UUID, execUser ...int) error {
	var bookmark model.Bookmark
	if err := self.db.Where("id = ?", id).First(&bookmark).Error; err != nil {
		return err
	}
	bookmark.IsDeleted = true
	bookmark.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&bookmark).Error
}

func (self *BookmarkRepositoryPostgresImpl) DeleteBookmarkByOrderNo(orderNo int, execUser ...int) error {
	var bookmark model.Bookmark
	if err := self.db.Where("order_no = ?", orderNo).First(&bookmark).Error; err != nil {
		return err
	}
	bookmark.IsDeleted = true
	bookmark.SetTraceInfoUpdated(execUser...)
	return self.db.Save(&bookmark).Error
}

func (self *BookmarkRepositoryPostgresImpl) DeleteBookmarkHard(id uuid.UUID, execUser ...int) error {
	var bookmark model.Bookmark
	if err := self.db.Where("id = ?", id).First(&bookmark).Error; err != nil {
		return err
	}
	return self.db.Delete(&bookmark).Error
}

func (self *BookmarkRepositoryPostgresImpl) DeleteBookmarkHardByOrderNo(orderNo int, execUser ...int) error {
	var bookmark model.Bookmark
	if err := self.db.Where("order_no = ?", orderNo).First(&bookmark).Error; err != nil {
		return err
	}
	return self.db.Delete(&bookmark).Error
}

func (self *BookmarkRepositoryPostgresImpl) GetBookmarkPaging(ctx context.Context, userOrder int, paging *model.PagingInfo) ([]*model.Bookmark, error) {
	offset := (paging.Page - 1) * paging.Limit
	bookmarks := make([]*model.Bookmark, 0, paging.Limit)
	err := self.db.WithContext(ctx).Where("user_id = ?", userOrder).Order("order_no DESC").Offset(offset).Limit(paging.Limit).Find(&bookmarks).Error
	if err != nil {
		return nil, err
	}

	return bookmarks, nil
}

func (self *BookmarkRepositoryPostgresImpl) GetBookmarkCount(ctx context.Context, userOrder int) (int64, error) {
	var result int64
	err := self.db.WithContext(ctx).Model(&model.Bookmark{}).Where("user_id = ?", userOrder).Count(&result).Error
	if err != nil {
		return 0, err
	}
	return result, nil
}

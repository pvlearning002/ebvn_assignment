package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	repository_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type Bookmark interface {
	CreateBookmark(ctx context.Context, bookmarkInput *model.BookmarkInput, userId uuid.UUID, execUser ...int) (*model.Bookmark, error)
}

type bookmarkService struct {
	bookmarkRepo      repo_bookmark.BookmarkRepository
	userRepo          repository_user.UserRepository
	shortenURLService ShortenURL
	logger            utils.LoggerUtils
}

func NewBookmarkService(bookmarkRepo repo_bookmark.BookmarkRepository, userRepo repository_user.UserRepository, shortenURLService ShortenURL, logger utils.LoggerUtils) Bookmark {
	return &bookmarkService{bookmarkRepo: bookmarkRepo, userRepo: userRepo, shortenURLService: shortenURLService, logger: logger}
}

func (self *bookmarkService) CreateBookmark(ctx context.Context, bookmarkInput *model.BookmarkInput, userId uuid.UUID, execUser ...int) (*model.Bookmark, error) {
	user, err := self.userRepo.GetUserByID(userId)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	shorten_url, err := self.shortenURLService.CreateShortenLink(ctx, bookmarkInput.Url)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	bookmark := &model.Bookmark{
		Description: bookmarkInput.Description,
		Url:         bookmarkInput.Url,
		UserId:      user.OrderNo,
		Code:        shorten_url.KeyCode,
	}

	createdBookmark, err := self.bookmarkRepo.CreateBookmark(bookmark, execUser...)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return createdBookmark, nil
}

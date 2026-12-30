package service

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/pvlearning002/ebvn_assignment/internal/app/dto"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	repo_bookmark "github.com/pvlearning002/ebvn_assignment/internal/app/repository/bookmark"
	repository_user "github.com/pvlearning002/ebvn_assignment/internal/app/repository/user"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type Bookmark interface {
	CreateBookmark(ctx context.Context, execUser ...int) (*model.Bookmark, error)
	GetBookmarksPaging(ctx context.Context) (*dto.SuccessResponse[*model.BookmarkListPaging], error)
}

type InvalidPagingInputError struct {
	Err error
}

func (e *InvalidPagingInputError) Error() string {
	return e.Err.Error()
}

func (e *InvalidPagingInputError) Unwrap() error {
	return e.Err
}

type bookmarkService struct {
	bookmarkRepo      repo_bookmark.BookmarkRepository
	userRepo          repository_user.UserRepository
	shortenURLService ShortenURL
	request           utils.RequestUtils
	logger            utils.LoggerUtils
}

func NewBookmarkService(bookmarkRepo repo_bookmark.BookmarkRepository, userRepo repository_user.UserRepository, shortenURLService ShortenURL,
	request utils.RequestUtils, logger utils.LoggerUtils) Bookmark {
	return &bookmarkService{bookmarkRepo: bookmarkRepo, userRepo: userRepo, shortenURLService: shortenURLService, request: request, logger: logger}
}

func (self *bookmarkService) CreateBookmark(ctx context.Context, execUser ...int) (*model.Bookmark, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return nil, fmt.Errorf("request context is not a gin context")
	}

	input, _, userOrder, err := self.request.BindInputFromRequestWithAuth(ginCtx, &model.BookmarkInput{}, self.request.BindBody)
	if err != nil {
		return nil, err
	}

	bookmarkInput, ok := input.(*model.BookmarkInput)
	if !ok {
		return nil, fmt.Errorf("invalid bookmark input")
	}

	shorten_url, err := self.shortenURLService.CreateShortenLink(ctx, bookmarkInput.Url)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	bookmark := &model.Bookmark{
		Description: bookmarkInput.Description,
		Url:         bookmarkInput.Url,
		UserId:      userOrder,
		Code:        shorten_url.KeyCode,
	}
	executorIds := []int{userOrder}

	createdBookmark, err := self.bookmarkRepo.CreateBookmark(ctx, bookmark, executorIds...)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return nil, err
	}
	return createdBookmark, nil
}

func (self *bookmarkService) GetBookmarksPaging(ctx context.Context) (*dto.SuccessResponse[*model.BookmarkListPaging], error) {

	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return nil, fmt.Errorf("request context is not a gin context")
	}

	input, _, userOrder, err := self.request.BindInputFromRequestWithAuth(ginCtx, &model.PagingInfo{}, func(c *gin.Context, obj any) error {
		if err := self.request.BindQuery(c, obj); err != nil {
			return &InvalidPagingInputError{Err: err}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	paging, ok := input.(*model.PagingInfo)
	if !ok {
		return nil, fmt.Errorf("invalid bookmark input")
	}

	bookmarks, err := self.bookmarkRepo.GetBookmarkPaging(ctx, userOrder, paging)
	if err != nil {
		return nil, err
	}
	count, err := self.bookmarkRepo.GetBookmarkCount(ctx, userOrder)
	if err != nil {
		return nil, err
	}
	data := &model.BookmarkListPaging{
		Bookmarks: bookmarks,
		Count:     count,
	}
	result := &dto.SuccessResponse[*model.BookmarkListPaging]{
		Data: data,
		Pagination: &dto.Pagination{
			Page:  paging.Page,
			Limit: paging.Limit,
			Total: count,
		},
	}
	return result, nil
}

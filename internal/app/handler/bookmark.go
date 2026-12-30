package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pvlearning002/ebvn_assignment/internal/app/dto"
	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/app/service"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
)

type Bookmark interface {
	CreateBookmark(c *gin.Context)
	GetBookmarksPaging(c *gin.Context)
}

type bookmarkHandler struct {
	bookmarkService service.Bookmark
	cfg             config.Config
	request         utils.RequestUtils
	response        utils.ResponseUtils
	logger          utils.LoggerUtils
}

type bookmarkPagingResponse struct {
	Message    string                    `json:"message,omitempty"`
	Data       *model.BookmarkListPaging `json:"data,omitempty"`
	Pagination *dto.Pagination           `json:"pagination,omitempty"`
}

func NewBookmarkHandler(bookmarkService service.Bookmark,
	logger utils.LoggerUtils, request utils.RequestUtils, response utils.ResponseUtils, cfg config.Config) Bookmark {
	return &bookmarkHandler{bookmarkService: bookmarkService, logger: logger, request: request, response: response, cfg: cfg}
}

// CreateBookmark handles the HTTP request for creating a bookmark.
// @Summary Create Bookmark
// @Description CreateBookmark handles the HTTP request for creating a bookmark.
// @Tags bookmark
// @Security BearerAuth
// @Accept application/json
// @Produce application/json
// @Param input body model.BookmarkInput true "Input required"
// @Success 200 {object} model.Bookmark
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /v1/bookmarks [post]
func (self *bookmarkHandler) CreateBookmark(c *gin.Context) {
	bookmark, err := self.bookmarkService.CreateBookmark(c)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		if c.IsAborted() {
			return
		}
		resCode, response := self.response.GetErrorDB(err)
		c.AbortWithStatusJSON(resCode, response)
		return
	}
	c.JSON(http.StatusOK, &dto.SuccessResponse[model.Bookmark]{
		Message: "Bookmark added successfully",
		Data:    *bookmark,
	})
}

// GetBookmarksPaging handles the HTTP request for listing bookmarks.
// @Summary List bookmarks
// @Description Get a paginated list of the authenticated user's bookmarks.
// @Tags bookmark
// @Security BearerAuth
// @Produce application/json
// @Param page query int true "Page number" minimum(1)
// @Param limit query int true "Page size" minimum(1) maximum(50)
// @Param search query string false "Search term (filtering is not yet implemented)"
// @Success 200 {object} bookmarkPagingResponse
// @Failure 400 {object} utils.ResponseMessage
// @Failure 401 {object} utils.ResponseMessage
// @Failure 500 {object} utils.ResponseMessage
// @Router /v1/bookmarks_list [get]
func (self *bookmarkHandler) GetBookmarksPaging(c *gin.Context) {
	result, err := self.bookmarkService.GetBookmarksPaging(c)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		if c.IsAborted() {
			return
		}
		var inputErr *service.InvalidPagingInputError
		if errors.As(err, &inputErr) {
			c.AbortWithStatusJSON(http.StatusBadRequest, self.response.GetInputFieldError(inputErr.Err))
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, self.response.GetErrorInternalServer())
		return
	}
	c.JSON(http.StatusOK, result)
}

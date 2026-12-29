package handler

import (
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
}

type bookmarkHandler struct {
	bookmarkService service.Bookmark
	cfg             config.Config
	request         utils.RequestUtils
	response        utils.ResponseUtils
	logger          utils.LoggerUtils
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
	bookmarkInput := &model.BookmarkInput{}
	if err := self.request.BindBody(c, bookmarkInput); err != nil {
		self.logger.WriteLogError(err.Error())
		c.AbortWithStatusJSON(http.StatusBadRequest, self.response.GetInputFieldError(err))
		return
	}
	bookmark, err := self.bookmarkService.CreateBookmark(c, bookmarkInput)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		resCode, response := self.response.GetErrorDB(err)
		c.AbortWithStatusJSON(resCode, response)
		return
	}
	c.JSON(http.StatusOK, &dto.SuccessResponse[model.Bookmark]{
		Message: "Bookmark added successfully",
		Data:    *bookmark,
	})
}

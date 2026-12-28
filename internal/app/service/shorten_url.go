package service

import (
	"context"

	"github.com/pvlearning002/ebvn_assignment/internal/app/model"
	"github.com/pvlearning002/ebvn_assignment/internal/app/repository"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"

	"errors"

	"github.com/redis/go-redis/v9"
)

// ShortenURL defines the interface for shortening URLs.
type ShortenURL interface {
	GenerateKey(ctx context.Context) (string, error)
	CreateShortenLink(ctx context.Context, url string) (*model.ShortenLinkOutput, error)
	GetUrlByCode(ctx context.Context, keyCode string) (string, error)
}

// shortenURLService is the implementation of the ShortenURLService interface.
type shortenURLService struct {
	urlStorage  repository.URLStorage
	cfg         config.Config
	logger      utils.LoggerUtils
	stringUtils utils.StringUtils
}

// NewShortenURLService creates a new instance of the shortenURLService with the provided URL storage and configuration.
func NewShortenURLService(urlStorage repository.URLStorage, cfg config.Config, logger utils.LoggerUtils, stringUtils utils.StringUtils) ShortenURL {
	return &shortenURLService{
		urlStorage:  urlStorage,
		cfg:         cfg,
		logger:      logger,
		stringUtils: stringUtils,
	}
}

func (self *shortenURLService) GenerateKey(ctx context.Context) (string, error) {
	key, err := self.stringUtils.GenerateRandomString(self.cfg.KeycodeLengthDefault)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return self.cfg.StringEmpty, err
	}
	url_check, _ := self.urlStorage.GetURL(ctx, key)
	for url_check != self.cfg.StringEmpty {
		key, err = self.stringUtils.GenerateRandomString(self.cfg.KeycodeLengthDefault)
		if err != nil {
			self.logger.WriteLogError(err.Error())
			return self.cfg.StringEmpty, err
		}
		url_check, _ = self.urlStorage.GetURL(ctx, key)
	}

	return key, nil
}

// ShortenURL shortens the provided original URL and returns the shortened URL.
func (self *shortenURLService) CreateShortenLink(ctx context.Context, url string) (*model.ShortenLinkOutput, error) {
	key, err := self.GenerateKey(ctx)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return &model.ShortenLinkOutput{KeyCode: self.cfg.StringEmpty, Message: err.Error()}, err
	}

	err = self.urlStorage.StoreURL(ctx, key, url)
	if err != nil {
		self.logger.WriteLogError(err.Error())
		return &model.ShortenLinkOutput{KeyCode: self.cfg.StringEmpty, Message: err.Error()}, err
	}
	return &model.ShortenLinkOutput{KeyCode: key, Message: "Shorten URL generated successfully"}, nil
}

// ShortenURL shortens the provided original URL and returns the shortened URL.

func (self *shortenURLService) GetUrlByCode(
	ctx context.Context,
	keyCode string,
) (string, error) {

	url, err := self.urlStorage.GetURL(ctx, keyCode)

	if errors.Is(err, redis.Nil) {
		self.logger.WriteLogError(err.Error())
		return self.cfg.StringEmpty, nil
	}

	if err != nil {
		self.logger.WriteLogError(err.Error())
		return self.cfg.StringEmpty, err
	}

	return url, nil
}

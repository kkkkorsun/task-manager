package service

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go-url-shortener/internal/models"
	"go-url-shortener/internal/repository"
	"go-url-shortener/internal/shortcode"
)

var ErrValidation = errors.New("validation failed")

type LinkService struct {
	links   repository.LinkRepository
	baseURL string
}

type CreateLinkInput struct {
	OriginalURL string
}

type LinkResult struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	OriginalURL string `json:"originalUrl"`
	ShortURL    string `json:"shortUrl"`
}

func NewLinkService(links repository.LinkRepository, baseURL string) *LinkService {
	return &LinkService{
		links:   links,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (s *LinkService) Create(ctx context.Context, input CreateLinkInput) (*LinkResult, error) {
	input.OriginalURL = strings.TrimSpace(input.OriginalURL)

	if !isURLValid(input.OriginalURL) {
		return nil, ErrValidation
	}

	link, err := s.links.Create(ctx, repository.CreateLinkParams{
		OriginalURL: input.OriginalURL,
	})
	if err != nil {
		return nil, err
	}

	code := shortcode.Encode(link.ID)

	link, err = s.links.UpdateCode(ctx, repository.UpdateCodeParams{
		ID:   link.ID,
		Code: code,
	})
	if err != nil {
		return nil, err
	}

	return toLinkResult(link, s.baseURL), nil
}

func (s *LinkService) GetByCode(ctx context.Context, code string) (*LinkResult, error) {
	link, err := s.links.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	return toLinkResult(link, s.baseURL), nil
}

func toLinkResult(link *models.Link, baseURL string) *LinkResult {
	return &LinkResult{
		ID:          link.ID,
		Code:        link.Code,
		OriginalURL: link.OriginalURL,
		ShortURL:    baseURL + "/" + link.Code,
	}
}

func isURLValid(value string) bool {
	parsedURL, err := url.ParseRequestURI(value)
	if err != nil {
		return false
	}

	return parsedURL.Scheme != "" && parsedURL.Host != ""
}

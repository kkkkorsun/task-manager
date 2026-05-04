package repository

import (
	"context"

	"go-url-shortener/internal/models"
)

type CreateLinkParams struct {
	OriginalURL string
}

type UpdateCodeParams struct {
	ID   int64
	Code string
}

type LinkRepository interface {
	Create(ctx context.Context, params CreateLinkParams) (*models.Link, error)
	UpdateCode(ctx context.Context, params UpdateCodeParams) (*models.Link, error)
	GetByCode(ctx context.Context, code string) (*models.Link, error)
}

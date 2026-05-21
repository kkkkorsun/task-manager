package service

import (
	"context"
	"errors"
	"testing"

	"go-url-shortener/internal/models"
	"go-url-shortener/internal/repository"
)

func TestLinkServiceCreateSuccess(t *testing.T) {
	links := &stubLinkRepository{
		createFn: func(_ context.Context, params repository.CreateLinkParams) (*models.Link, error) {
			return &models.Link{
				ID:          125,
				OriginalURL: params.OriginalURL,
			}, nil
		},
		updateCodeFn: func(_ context.Context, params repository.UpdateCodeParams) (*models.Link, error) {
			if params.ID != 125 {
				t.Fatalf("expected id 125, got %d", params.ID)
			}
			if params.Code != "21" {
				t.Fatalf("expected code 21, got %s", params.Code)
			}

			return &models.Link{
				ID:          params.ID,
				Code:        params.Code,
				OriginalURL: "https://example.com",
			}, nil
		},
	}

	service := NewLinkService(links, "http://localhost:8080")

	link, err := service.Create(context.Background(), CreateLinkInput{
		OriginalURL: "https://example.com",
	})
	if err != nil {
		t.Fatalf("create returned error: %v", err)
	}

	if link.Code != "21" {
		t.Fatalf("expected code 21, got %s", link.Code)
	}
	if link.ShortURL != "http://localhost:8080/21" {
		t.Fatalf("unexpected short url: %s", link.ShortURL)
	}
}

func TestLinkServiceCreateValidation(t *testing.T) {
	service := NewLinkService(&stubLinkRepository{}, "http://localhost:8080")

	_, err := service.Create(context.Background(), CreateLinkInput{
		OriginalURL: "not-a-url",
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestLinkServiceGetByCode(t *testing.T) {
	links := &stubLinkRepository{
		getByCodeFn: func(_ context.Context, code string) (*models.Link, error) {
			return &models.Link{
				ID:          125,
				Code:        code,
				OriginalURL: "https://example.com",
			}, nil
		},
	}

	service := NewLinkService(links, "http://localhost:8080")

	link, err := service.GetByCode(context.Background(), "21")
	if err != nil {
		t.Fatalf("get by code returned error: %v", err)
	}

	if link.Code != "21" {
		t.Fatalf("expected code 21, got %s", link.Code)
	}
	if link.OriginalURL != "https://example.com" {
		t.Fatalf("unexpected original url: %s", link.OriginalURL)
	}
}

type stubLinkRepository struct {
	createFn     func(ctx context.Context, params repository.CreateLinkParams) (*models.Link, error)
	updateCodeFn func(ctx context.Context, params repository.UpdateCodeParams) (*models.Link, error)
	getByCodeFn  func(ctx context.Context, code string) (*models.Link, error)
}

func (r *stubLinkRepository) Create(ctx context.Context, params repository.CreateLinkParams) (*models.Link, error) {
	if r.createFn != nil {
		return r.createFn(ctx, params)
	}

	return nil, nil
}

func (r *stubLinkRepository) UpdateCode(ctx context.Context, params repository.UpdateCodeParams) (*models.Link, error) {
	if r.updateCodeFn != nil {
		return r.updateCodeFn(ctx, params)
	}

	return nil, nil
}

func (r *stubLinkRepository) GetByCode(ctx context.Context, code string) (*models.Link, error) {
	if r.getByCodeFn != nil {
		return r.getByCodeFn(ctx, code)
	}

	return nil, repository.ErrNotFound
}

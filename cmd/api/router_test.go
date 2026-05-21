package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-url-shortener/internal/http/handlers"
	"go-url-shortener/internal/models"
	"go-url-shortener/internal/repository"
	"go-url-shortener/internal/service"
)

func TestShortenerFlow(t *testing.T) {
	linkRepo := newMemoryLinkRepository()
	linkService := service.NewLinkService(linkRepo, "http://localhost:8080")
	linkHandler := handlers.NewLinkHandler(linkService)
	router := newRouter(linkHandler)

	shortenRecorder := performJSONRequest(t, router, http.MethodPost, "/shorten", map[string]string{
		"url": "https://example.com",
	})
	if shortenRecorder.Code != http.StatusCreated {
		t.Fatalf("expected shorten status 201, got %d", shortenRecorder.Code)
	}

	var shortenResponse struct {
		Code        string `json:"code"`
		OriginalURL string `json:"originalUrl"`
		ShortURL    string `json:"shortUrl"`
	}
	if err := json.Unmarshal(shortenRecorder.Body.Bytes(), &shortenResponse); err != nil {
		t.Fatalf("decode shorten response: %v", err)
	}
	if shortenResponse.Code == "" {
		t.Fatal("expected code in response")
	}

	detailsRequest := httptest.NewRequest(http.MethodGet, "/links/"+shortenResponse.Code, nil)
	detailsRecorder := httptest.NewRecorder()
	router.ServeHTTP(detailsRecorder, detailsRequest)
	if detailsRecorder.Code != http.StatusOK {
		t.Fatalf("expected details status 200, got %d", detailsRecorder.Code)
	}

	redirectRequest := httptest.NewRequest(http.MethodGet, "/"+shortenResponse.Code, nil)
	redirectRecorder := httptest.NewRecorder()
	router.ServeHTTP(redirectRecorder, redirectRequest)
	if redirectRecorder.Code != http.StatusFound {
		t.Fatalf("expected redirect status 302, got %d", redirectRecorder.Code)
	}
	if redirectRecorder.Header().Get("Location") != "https://example.com" {
		t.Fatalf("unexpected redirect location: %s", redirectRecorder.Header().Get("Location"))
	}
}

func performJSONRequest(t *testing.T, handler http.Handler, method, path string, payload any) *httptest.ResponseRecorder {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}

	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

type memoryLinkRepository struct {
	nextID int64
	links  map[string]*models.Link
	ids    map[int64]*models.Link
}

func newMemoryLinkRepository() *memoryLinkRepository {
	return &memoryLinkRepository{
		nextID: 1,
		links:  make(map[string]*models.Link),
		ids:    make(map[int64]*models.Link),
	}
}

func (r *memoryLinkRepository) Create(_ context.Context, params repository.CreateLinkParams) (*models.Link, error) {
	link := &models.Link{
		ID:          r.nextID,
		OriginalURL: params.OriginalURL,
		CreatedAt:   time.Now().UTC(),
	}

	r.ids[link.ID] = link
	r.nextID++

	return link, nil
}

func (r *memoryLinkRepository) UpdateCode(_ context.Context, params repository.UpdateCodeParams) (*models.Link, error) {
	link, ok := r.ids[params.ID]
	if !ok {
		return nil, repository.ErrNotFound
	}

	link.Code = params.Code
	r.links[link.Code] = link

	return link, nil
}

func (r *memoryLinkRepository) GetByCode(_ context.Context, code string) (*models.Link, error) {
	link, ok := r.links[code]
	if !ok {
		return nil, repository.ErrNotFound
	}

	return link, nil
}

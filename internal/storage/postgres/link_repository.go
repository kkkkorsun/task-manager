package postgres

import (
	"context"
	"errors"
	"fmt"

	"go-url-shortener/internal/models"
	"go-url-shortener/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LinkRepository struct {
	pool *pgxpool.Pool
}

func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{pool: pool}
}

func (r *LinkRepository) Create(ctx context.Context, params repository.CreateLinkParams) (*models.Link, error) {
	query := `
		INSERT INTO links (original_url)
		VALUES ($1)
		RETURNING id, code, original_url, created_at
	`

	link := &models.Link{}
	err := r.pool.QueryRow(ctx, query, params.OriginalURL).
		Scan(&link.ID, &link.Code, &link.OriginalURL, &link.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create link: %w", err)
	}

	return link, nil
}

func (r *LinkRepository) UpdateCode(ctx context.Context, params repository.UpdateCodeParams) (*models.Link, error) {
	query := `
		UPDATE links
		SET code = $2
		WHERE id = $1
		RETURNING id, code, original_url, created_at
	`

	link := &models.Link{}
	err := r.pool.QueryRow(ctx, query, params.ID, params.Code).
		Scan(&link.ID, &link.Code, &link.OriginalURL, &link.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		if isUniqueViolation(err) {
			return nil, repository.ErrAlreadyExists
		}

		return nil, fmt.Errorf("update link code: %w", err)
	}

	return link, nil
}

func (r *LinkRepository) GetByCode(ctx context.Context, code string) (*models.Link, error) {
	query := `
		SELECT id, code, original_url, created_at
		FROM links
		WHERE code = $1
	`

	link := &models.Link{}
	err := r.pool.QueryRow(ctx, query, code).
		Scan(&link.ID, &link.Code, &link.OriginalURL, &link.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("get link by code: %w", err)
	}

	return link, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}

	return false
}

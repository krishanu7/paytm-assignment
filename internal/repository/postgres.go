package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrAlreadyExists    = errors.New("already exists")
	ErrDuplicateAutoURL = errors.New("duplicate auto url detected")
)

type Repository interface {
	NextID(ctx context.Context) (uint64, error)
	Create(ctx context.Context, id uint64, originalURL, shortCode string, isCustom bool) error
	FindByCode(ctx context.Context, shortCode string) (string, error)
	FindByURL(ctx context.Context, originalURL string) (string, error)
}

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) NextID(ctx context.Context) (uint64, error) {
	var id uint64
	err := r.pool.QueryRow(ctx, "SELECT nextval('url_id_seq')").Scan(&id)
	return id, err
}

func (r *PostgresRepository) Create(ctx context.Context, id uint64, originalURL, shortCode string, isCustom bool) error {
	query := `
		INSERT INTO urls (id, original_url, short_code, is_custom_alias)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.pool.Exec(ctx, query, id, originalURL, shortCode, isCustom)
	if err != nil {
		errStr := err.Error()
		if contains(errStr, "duplicate key") || contains(errStr, "23505") {
			if contains(errStr, "idx_urls_short_code") {
				return ErrAlreadyExists
			}
			if contains(errStr, "idx_urls_original_url_auto") {
				return ErrDuplicateAutoURL
			}
			return ErrAlreadyExists // fallback
		}
		return err
	}
	return nil
}

func (r *PostgresRepository) FindByCode(ctx context.Context, shortCode string) (string, error) {
	var originalURL string
	err := r.pool.QueryRow(ctx, "SELECT original_url FROM urls WHERE short_code = $1", shortCode).Scan(&originalURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return originalURL, nil
}

func (r *PostgresRepository) FindByURL(ctx context.Context, originalURL string) (string, error) {
	var shortCode string
	// Only lookup auto-generated codes, custom aliases should be ignored here
	err := r.pool.QueryRow(ctx, "SELECT short_code FROM urls WHERE original_url = $1 AND is_custom_alias = FALSE LIMIT 1", originalURL).Scan(&shortCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return shortCode, nil
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

type Repository interface {
	NextID(ctx context.Context) (uint64, error)
	Create(ctx context.Context, id uint64, originalURL, shortCode string) error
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

func (r *PostgresRepository) Create(ctx context.Context, id uint64, originalURL, shortCode string) error {
	query := `
		INSERT INTO urls (id, original_url, short_code)
		VALUES ($1, $2, $3)
	`
	_, err := r.pool.Exec(ctx, query, id, originalURL, shortCode)
	if err != nil {
		// Basic check for unique violation on short_code
		// In pgx, we can cast the err to a pgconn.PgError to check the SQLState
		// but string matching is simple enough for this scope without importing pgconn
		if err.Error() != "" && (contains(err.Error(), "duplicate key") || contains(err.Error(), "23505")) {
			return ErrAlreadyExists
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
	err := r.pool.QueryRow(ctx, "SELECT short_code FROM urls WHERE original_url = $1 LIMIT 1", originalURL).Scan(&shortCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return shortCode, nil
}

// contains is a tiny helper to avoid importing "strings" just for this if not needed,
// but since we probably use it, let's just do a manual check or import strings
func contains(s, substr string) bool {
	// A simple substring search
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

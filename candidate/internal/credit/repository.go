// Package credit manages the pool of credits of each provider.
package credit

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInsufficientCredits = errors.New("insufficient credits")

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// Consume removes one credit from the provider pool.
// It returns ErrInsufficientCredits when the pool is empty.
func (r *PostgresRepository) Consume(ctx context.Context, provider string) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE provider_credit SET credits = credits - 1 WHERE provider = $1 AND credits > 0`,
		provider,
	)
	if err != nil {
		return fmt.Errorf("consume credit: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrInsufficientCredits
	}
	return nil
}

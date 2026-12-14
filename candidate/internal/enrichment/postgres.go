package enrichment

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fullenrich-light/internal/field"
)

const columns = `id, first_name, last_name, domain, fields, email, phone, gamertag, status, error, created_at, updated_at`

// implPostgresRepository stores enrichments in the enrichment table.
type implPostgresRepository struct {
	DB *pgxpool.Pool
}

func InitPostgresRepository(db *pgxpool.Pool) Repository {
	return &implPostgresRepository{DB: db}
}

func (impl *implPostgresRepository) Insert(ctx context.Context, e Enrichment) error {
	_, err := impl.DB.Exec(ctx,
		`INSERT INTO enrichment (`+columns+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		e.ID, e.FirstName, e.LastName, e.Domain, toStrings(e.Fields), e.Email, e.Phone, e.Gamertag, e.Status, e.Error, e.CreatedAt, e.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert enrichment: %w", err)
	}
	return nil
}

func (impl *implPostgresRepository) Get(ctx context.Context, id uuid.UUID) (Enrichment, error) {
	row := impl.DB.QueryRow(ctx, `SELECT `+columns+` FROM enrichment WHERE id = $1`, id)
	e, err := scan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Enrichment{}, ErrNotFound
	}
	if err != nil {
		return Enrichment{}, fmt.Errorf("get enrichment: %w", err)
	}
	return e, nil
}

// Update saves the data found by the providers and the status.
func (impl *implPostgresRepository) Update(ctx context.Context, e Enrichment) error {
	tag, err := impl.DB.Exec(ctx,
		`UPDATE enrichment SET email = $2, phone = $3, gamertag = $4, status = $5, error = $6, updated_at = now() WHERE id = $1`,
		e.ID, e.Email, e.Phone, e.Gamertag, e.Status, e.Error,
	)
	if err != nil {
		return fmt.Errorf("update enrichment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (impl *implPostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := impl.DB.Exec(ctx, `DELETE FROM enrichment WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete enrichment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns one page of enrichments, newest first. The id breaks ties so pages are stable.
func (impl *implPostgresRepository) List(ctx context.Context, req ListEnrichmentsRequest) ([]Enrichment, error) {
	rows, err := impl.DB.Query(ctx,
		`SELECT `+columns+` FROM enrichment
		 WHERE ($1::text IS NULL OR status = $1)
		 ORDER BY created_at DESC, id LIMIT $2 OFFSET $3`,
		req.Status, req.Limit, req.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list enrichments: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Enrichment, error) { return scan(row) })
	if err != nil {
		return nil, fmt.Errorf("list enrichments: %w", err)
	}
	return list, nil
}

func scan(row pgx.Row) (Enrichment, error) {
	var e Enrichment
	var fields []string
	err := row.Scan(&e.ID, &e.FirstName, &e.LastName, &e.Domain, &fields, &e.Email, &e.Phone, &e.Gamertag, &e.Status, &e.Error, &e.CreatedAt, &e.UpdatedAt)
	for _, f := range fields {
		e.Fields = append(e.Fields, field.Field(f))
	}
	return e, err
}

func toStrings(fields []field.Field) []string {
	s := make([]string, 0, len(fields))
	for _, f := range fields {
		s = append(s, string(f))
	}
	return s
}

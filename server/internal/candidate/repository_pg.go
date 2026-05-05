package candidate

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgRepository struct {
	pool *pgxpool.Pool
}

func NewPgRepository(pool *pgxpool.Pool) Repository {
	return &pgRepository{pool: pool}
}

func (r *pgRepository) List(ctx context.Context, page, perPage int) ([]*Candidate, int, error) {
	offset := (page - 1) * perPage

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM candidates`).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, first_name, last_name, email, phone, picture, skills
		FROM candidates
		ORDER BY id
		LIMIT $1 OFFSET $2
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	candidates := make([]*Candidate, 0)
	for rows.Next() {
		c := &Candidate{}
		if err := rows.Scan(&c.ID, &c.FirstName, &c.LastName, &c.Email, &c.Phone, &c.Picture, &c.Skills); err != nil {
			return nil, 0, err
		}
		candidates = append(candidates, c)
	}

	return candidates, total, rows.Err()
}

func (r *pgRepository) GetByID(ctx context.Context, id int) (*Candidate, error) {
	c := &Candidate{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, first_name, last_name, email, phone, picture, skills
		FROM candidates
		WHERE id = $1
	`, id).Scan(&c.ID, &c.FirstName, &c.LastName, &c.Email, &c.Phone, &c.Picture, &c.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*Candidate, error) {
	c := &Candidate{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, first_name, last_name, email, phone, picture, skills
		FROM candidates
		WHERE email = $1
	`, email).Scan(&c.ID, &c.FirstName, &c.LastName, &c.Email, &c.Phone, &c.Picture, &c.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (r *pgRepository) Create(ctx context.Context, c *Candidate) (*Candidate, error) {
	if c.Skills == nil {
		c.Skills = []string{}
	}
	created := &Candidate{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO candidates (first_name, last_name, email, phone, picture, skills)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, first_name, last_name, email, phone, picture, skills
	`, c.FirstName, c.LastName, c.Email, c.Phone, c.Picture, c.Skills).
		Scan(&created.ID, &created.FirstName, &created.LastName, &created.Email, &created.Phone, &created.Picture, &created.Skills)
	return created, err
}

func (r *pgRepository) Update(ctx context.Context, c *Candidate) (*Candidate, error) {
	if c.Skills == nil {
		c.Skills = []string{}
	}
	updated := &Candidate{}
	err := r.pool.QueryRow(ctx, `
		UPDATE candidates
		SET first_name = $1, last_name = $2, email = $3, phone = $4, picture = $5, skills = $6, updated_at = NOW()
		WHERE id = $7
		RETURNING id, first_name, last_name, email, phone, picture, skills
	`, c.FirstName, c.LastName, c.Email, c.Phone, c.Picture, c.Skills, c.ID).
		Scan(&updated.ID, &updated.FirstName, &updated.LastName, &updated.Email, &updated.Phone, &updated.Picture, &updated.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return updated, err
}

func (r *pgRepository) Delete(ctx context.Context, id int) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM candidates WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

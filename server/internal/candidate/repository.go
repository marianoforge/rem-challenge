package candidate

import "context"

type Repository interface {
	List(ctx context.Context, page, perPage int) ([]*Candidate, int, error)
	GetByID(ctx context.Context, id int) (*Candidate, error)
	FindByEmail(ctx context.Context, email string) (*Candidate, error)
	Create(ctx context.Context, c *Candidate) (*Candidate, error)
	Update(ctx context.Context, c *Candidate) (*Candidate, error)
	Delete(ctx context.Context, id int) error
}

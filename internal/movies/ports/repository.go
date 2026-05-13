package ports

import (
	"context"

	"desafio-api/internal/movies/domain"
)

// MovieRepository abstracts DynamoDB persistence.
type MovieRepository interface {
	Create(ctx context.Context, m domain.Movie) error
	Update(ctx context.Context, m domain.Movie) error
	Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (*domain.Movie, error)
	// pageToken is an opaque cursor from a previous List call (empty for first page).
	Scan(ctx context.Context, limit int32, pageToken string) ([]domain.Movie, string, error)
}

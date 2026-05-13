package query

import (
	"context"

	"desafio-api/internal/movies/domain"
	"desafio-api/internal/movies/ports"
)

// Service exposes read-side use cases without publishing events.
type Service struct {
	repo ports.MovieRepository
}

func NewService(repo ports.MovieRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context, id int64) (*domain.Movie, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, pageSize int32, pageToken string) ([]domain.Movie, string, error) {
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return s.repo.Scan(ctx, pageSize, pageToken)
}

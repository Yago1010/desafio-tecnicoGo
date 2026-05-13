package command

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"desafio-api/internal/movies/domain"
	"desafio-api/internal/movies/ports"
)

// Service orchestrates writes and publishes messaging events after persistence.
type Service struct {
	repo      ports.MovieRepository
	publisher ports.EventPublisher
}

func NewService(repo ports.MovieRepository, publisher ports.EventPublisher) *Service {
	return &Service{repo: repo, publisher: publisher}
}

type movieEvent struct {
	Type    string `json:"type"`
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Year    string `json:"year"`
	At      string `json:"at"`
}

func (s *Service) Create(ctx context.Context, title, year string) (*domain.Movie, error) {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)
	if title == "" || year == "" {
		return nil, domain.ErrValidation
	}
	m := domain.Movie{
		ID:    time.Now().UnixNano(),
		Title: title,
		Year:  year,
	}
	if err := s.repo.Create(ctx, m); err != nil {
		return nil, err
	}
	s.emit(ctx, "movie.created", m)
	return &m, nil
}

func (s *Service) Update(ctx context.Context, id int64, title, year string) (*domain.Movie, error) {
	title = strings.TrimSpace(title)
	year = strings.TrimSpace(year)
	if title == "" || year == "" {
		return nil, domain.ErrValidation
	}
	_, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	m := domain.Movie{ID: id, Title: title, Year: year}
	if err := s.repo.Update(ctx, m); err != nil {
		return nil, err
	}
	s.emit(ctx, "movie.updated", m)
	return &m, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	_, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	payload, _ := json.Marshal(movieEvent{
		Type: "movie.deleted",
		ID:   id,
		At:   time.Now().UTC().Format(time.RFC3339),
	})
	return s.publisher.Publish(ctx, "movie.deleted", payload)
}

func (s *Service) emit(ctx context.Context, key string, m domain.Movie) {
	payload, err := json.Marshal(movieEvent{
		Type:  key,
		ID:    m.ID,
		Title: m.Title,
		Year:  m.Year,
		At:    time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		slog.Error("event marshal", "err", err)
		return
	}
	if err := s.publisher.Publish(ctx, key, payload); err != nil {
		slog.Error("publish", "key", key, "err", err)
	}
}

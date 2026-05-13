package command

import (
	"context"
	"testing"

	"desafio-api/internal/movies/domain"
)

type memMovieRepo struct {
	items map[int64]domain.Movie
}

func (m *memMovieRepo) Create(ctx context.Context, mv domain.Movie) error {
	if m.items == nil {
		m.items = map[int64]domain.Movie{}
	}
	if _, exists := m.items[mv.ID]; exists {
		return nil
	}
	m.items[mv.ID] = mv
	return nil
}

func (m *memMovieRepo) Update(ctx context.Context, mv domain.Movie) error {
	if _, ok := m.items[mv.ID]; !ok {
		return domain.ErrMovieNotFound
	}
	m.items[mv.ID] = mv
	return nil
}

func (m *memMovieRepo) Delete(ctx context.Context, id int64) error {
	if _, ok := m.items[id]; !ok {
		return domain.ErrMovieNotFound
	}
	delete(m.items, id)
	return nil
}

func (m *memMovieRepo) Get(ctx context.Context, id int64) (*domain.Movie, error) {
	mv, ok := m.items[id]
	if !ok {
		return nil, domain.ErrMovieNotFound
	}
	cp := mv
	return &cp, nil
}

func (m *memMovieRepo) Scan(ctx context.Context, limit int32, pageToken string) ([]domain.Movie, string, error) {
	out := make([]domain.Movie, 0, len(m.items))
	for _, v := range m.items {
		out = append(out, v)
	}
	return out, "", nil
}

type memPublisher struct {
	keys   []string
	bodies [][]byte
}

func (p *memPublisher) Publish(ctx context.Context, routingKey string, body []byte) error {
	p.keys = append(p.keys, routingKey)
	p.bodies = append(p.bodies, append([]byte(nil), body...))
	return nil
}

func (p *memPublisher) Close() error { return nil }

func TestCreatePublishes(t *testing.T) {
	ctx := context.Background()
	repo := &memMovieRepo{items: map[int64]domain.Movie{}}
	pub := &memPublisher{}

	svc := NewService(repo, pub)
	m, err := svc.Create(ctx, "Inception", "2010")
	if err != nil || m.Title != "Inception" {
		t.Fatalf("create: %+v %v", m, err)
	}
	if len(pub.keys) != 1 || pub.keys[0] != "movie.created" {
		t.Fatalf("expected movie.created publish, got %+v", pub.keys)
	}
}

func TestUpdatePublishes(t *testing.T) {
	ctx := context.Background()
	id := int64(10)
	repo := &memMovieRepo{items: map[int64]domain.Movie{id: {ID: id, Title: "Old", Year: "2000"}}}
	pub := &memPublisher{}

	svc := NewService(repo, pub)
	mv, err := svc.Update(ctx, id, "New", "2020")
	if err != nil || mv.Title != "New" {
		t.Fatalf("update: %+v %v", mv, err)
	}

	var found bool
	for _, k := range pub.keys {
		if k == "movie.updated" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected movie.updated in %+v", pub.keys)
	}
}

func TestDeletePublishes(t *testing.T) {
	ctx := context.Background()
	id := int64(20)
	repo := &memMovieRepo{items: map[int64]domain.Movie{id: {ID: id, Title: "X", Year: "2001"}}}
	pub := &memPublisher{}

	svc := NewService(repo, pub)
	if err := svc.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if len(pub.keys) == 0 || pub.keys[len(pub.keys)-1] != "movie.deleted" {
		t.Fatalf("expected movie.deleted last, got %+v", pub.keys)
	}
}

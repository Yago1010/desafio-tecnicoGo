package application

import (
	"context"
	"testing"

	"desafio-api/internal/users/domain"
	"desafio-api/internal/users/ports"

	"golang.org/x/crypto/bcrypt"
)

type memRepo struct {
	byEmail map[string]*domain.User
	nextID  int
}

func newMemRepo() *memRepo {
	return &memRepo{byEmail: map[string]*domain.User{}}
}

func (m *memRepo) Create(ctx context.Context, email, passwordHash string) (*domain.User, error) {
	if _, ok := m.byEmail[email]; ok {
		return nil, domain.ErrEmailInUse
	}
	m.nextID++
	u := &domain.User{ID: "u-1", Email: email, PasswordHash: passwordHash}
	m.byEmail[email] = u
	return u, nil
}

func (m *memRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, domain.ErrInvalidCreds
	}
	return &domain.User{ID: u.ID, Email: u.Email, PasswordHash: u.PasswordHash}, nil
}

func TestRegisterLogin(t *testing.T) {
	var _ ports.UserRepository = (*memRepo)(nil)

	ctx := context.Background()
	repo := newMemRepo()
	svc := NewUserService(repo)

	u, err := svc.Register(ctx, "a@test.com", "password12")
	if err != nil || u.Email != "a@test.com" || u.ID == "" {
		t.Fatalf("register: %+v %v", u, err)
	}

	logged, err := svc.Login(ctx, "a@test.com", "password12")
	if err != nil || logged.ID != u.ID {
		t.Fatalf("login: %+v %v", logged, err)
	}

	garbage, err := svc.Login(ctx, "a@test.com", "wrong")
	if err != domain.ErrInvalidCreds || garbage != nil {
		t.Fatalf("expected invalid creds, got %+v %v", garbage, err)
	}
}

func TestPasswordHashedOnRegister(t *testing.T) {
	ctx := context.Background()
	repo := newMemRepo()
	svc := NewUserService(repo)
	_, err := svc.Register(ctx, "b@test.com", "secretpass")
	if err != nil {
		t.Fatal(err)
	}
	stored := repo.byEmail["b@test.com"].PasswordHash
	if err := bcrypt.CompareHashAndPassword([]byte(stored), []byte("secretpass")); err != nil {
		t.Fatalf("expected bcrypt hash stored: %v", err)
	}
}

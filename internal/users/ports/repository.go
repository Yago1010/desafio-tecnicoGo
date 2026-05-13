package ports

import (
	"context"

	"desafio-api/internal/users/domain"
)

// UserRepository is a port for persistence (hexagonal outward).
type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

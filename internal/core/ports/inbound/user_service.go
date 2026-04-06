package inbound

import (
	"backend/internal/core/domain"
	"context"
)

type UserService interface {
	Register(ctx context.Context, user *domain.User) error
	Login(ctx context.Context, email, password string) (string, error)
	GetUserByID(ctx context.Context, id string) (*domain.User, error)
}

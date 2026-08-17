package users

import (
	"context"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	UpdateRole(ctx context.Context, id string, role auth.Role) (*User, error)
	List(ctx context.Context) ([]User, error)
}

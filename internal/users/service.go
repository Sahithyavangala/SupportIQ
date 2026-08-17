package users

import (
	"context"
	"strings"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
)

type Service struct {
	repo   Repository
	tokens *auth.TokenIssuer
	// adminBootstrapEmail, if set, is granted the admin role on registration.
	// This is how the very first admin account gets created without a
	// chicken-and-egg "only an admin can create an admin" problem.
	adminBootstrapEmail string
}

func NewService(repo Repository, tokens *auth.TokenIssuer, adminBootstrapEmail string) *Service {
	return &Service{repo: repo, tokens: tokens, adminBootstrapEmail: strings.ToLower(strings.TrimSpace(adminBootstrapEmail))}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (*AuthResponse, error) {
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Email) == "" || len(in.Password) < 8 {
		return nil, ErrInvalidInput
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	role := auth.RoleUser
	if s.adminBootstrapEmail != "" && email == s.adminBootstrapEmail {
		role = auth.RoleAdmin
	}

	u := &User{
		Name:         in.Name,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	token, err := s.tokens.Generate(u.ID, string(u.Role))
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: *u}, nil
}

func (s *Service) Login(ctx context.Context, in LoginInput) (*AuthResponse, error) {
	u, err := s.repo.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil {
		if err == ErrNotFound {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !auth.CheckPassword(u.PasswordHash, in.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(u.ID, string(u.Role))
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: *u}, nil
}

func (s *Service) Get(ctx context.Context, id string) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) UpdateRole(ctx context.Context, id string, role auth.Role) (*User, error) {
	if !role.Valid() {
		return nil, ErrInvalidInput
	}
	return s.repo.UpdateRole(ctx, id, role)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

package users

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/google/uuid"
)

// fakeRepository is a minimal in-memory Repository used only for testing
// the service layer in isolation from MongoDB.
type fakeRepository struct {
	mu    sync.Mutex
	byID  map[string]User
	email map[string]string // email -> id
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{byID: make(map[string]User), email: make(map[string]string)}
}

func (r *fakeRepository) Create(ctx context.Context, u *User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.email[u.Email]; exists {
		return ErrEmailTaken
	}
	u.ID = uuid.NewString()
	u.CreatedAt = time.Now().UTC()
	r.byID[u.ID] = *u
	r.email[u.Email] = u.ID
	return nil
}

func (r *fakeRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, ok := r.email[email]
	if !ok {
		return nil, ErrNotFound
	}
	u := r.byID[id]
	return &u, nil
}

func (r *fakeRepository) GetByID(ctx context.Context, id string) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (r *fakeRepository) UpdateRole(ctx context.Context, id string, role auth.Role) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	u.Role = role
	r.byID[id] = u
	return &u, nil
}

func (r *fakeRepository) List(ctx context.Context) ([]User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	users := make([]User, 0, len(r.byID))
	for _, u := range r.byID {
		users = append(users, u)
	}
	return users, nil
}

func newTestService(adminEmail string) *Service {
	return NewService(newFakeRepository(), auth.NewTokenIssuer("test-secret", time.Hour), adminEmail)
}

func TestRegister_ValidatesInput(t *testing.T) {
	svc := newTestService("")
	ctx := context.Background()

	_, err := svc.Register(ctx, RegisterInput{Name: "", Email: "a@b.com", Password: "longenough"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty name, got %v", err)
	}

	_, err = svc.Register(ctx, RegisterInput{Name: "A", Email: "a@b.com", Password: "short"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for short password, got %v", err)
	}
}

func TestRegister_DefaultsToUserRole(t *testing.T) {
	svc := newTestService("")
	out, err := svc.Register(context.Background(), RegisterInput{Name: "A", Email: "a@b.com", Password: "longenough"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.User.Role != auth.RoleUser {
		t.Errorf("expected role %q, got %q", auth.RoleUser, out.User.Role)
	}
	if out.Token == "" {
		t.Error("expected a token to be issued")
	}
}

func TestRegister_BootstrapsAdminByEmail(t *testing.T) {
	svc := newTestService("admin@supportiq.dev")
	out, err := svc.Register(context.Background(), RegisterInput{Name: "Admin", Email: "admin@supportiq.dev", Password: "longenough"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.User.Role != auth.RoleAdmin {
		t.Errorf("expected bootstrap email to get role %q, got %q", auth.RoleAdmin, out.User.Role)
	}
}

func TestRegister_RejectsDuplicateEmail(t *testing.T) {
	svc := newTestService("")
	ctx := context.Background()
	in := RegisterInput{Name: "A", Email: "dupe@example.com", Password: "longenough"}

	if _, err := svc.Register(ctx, in); err != nil {
		t.Fatalf("unexpected error on first register: %v", err)
	}
	if _, err := svc.Register(ctx, in); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken on duplicate register, got %v", err)
	}
}

func TestLogin_RejectsWrongPassword(t *testing.T) {
	svc := newTestService("")
	ctx := context.Background()
	in := RegisterInput{Name: "A", Email: "a@b.com", Password: "correct-password"}
	if _, err := svc.Register(ctx, in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err := svc.Login(ctx, LoginInput{Email: "a@b.com", Password: "wrong-password"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_SucceedsWithCorrectPassword(t *testing.T) {
	svc := newTestService("")
	ctx := context.Background()
	in := RegisterInput{Name: "A", Email: "a@b.com", Password: "correct-password"}
	if _, err := svc.Register(ctx, in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out, err := svc.Login(ctx, LoginInput{Email: "a@b.com", Password: "correct-password"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Token == "" {
		t.Error("expected a token to be issued on login")
	}
}

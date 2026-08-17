package auth

import (
	"testing"
	"time"
)

func TestTokenIssuer_GenerateAndParse(t *testing.T) {
	issuer := NewTokenIssuer("test-secret", time.Hour)

	token, err := issuer.Generate("user-123", string(RoleAgent))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	claims, err := issuer.Parse(token)
	if err != nil {
		t.Fatalf("unexpected error parsing valid token: %v", err)
	}
	if claims.UserID != "user-123" {
		t.Errorf("expected UserID %q, got %q", "user-123", claims.UserID)
	}
	if claims.Role != string(RoleAgent) {
		t.Errorf("expected Role %q, got %q", RoleAgent, claims.Role)
	}
}

func TestTokenIssuer_RejectsExpiredToken(t *testing.T) {
	issuer := NewTokenIssuer("test-secret", -time.Hour) // already expired

	token, err := issuer.Generate("user-123", string(RoleUser))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := issuer.Parse(token); err == nil {
		t.Error("expected expired token to fail parsing")
	}
}

func TestTokenIssuer_RejectsWrongSecret(t *testing.T) {
	issuer := NewTokenIssuer("test-secret", time.Hour)
	token, err := issuer.Generate("user-123", string(RoleUser))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	other := NewTokenIssuer("different-secret", time.Hour)
	if _, err := other.Parse(token); err == nil {
		t.Error("expected token signed with a different secret to fail parsing")
	}
}

package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash == "correct-horse-battery-staple" {
		t.Fatal("expected password to be hashed, not stored in plaintext")
	}

	if !CheckPassword(hash, "correct-horse-battery-staple") {
		t.Error("expected correct password to match")
	}
	if CheckPassword(hash, "wrong-password") {
		t.Error("expected incorrect password to be rejected")
	}
}

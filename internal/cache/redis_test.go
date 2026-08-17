package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
)

func newTestClient(t *testing.T) *Client {
	t.Helper()
	mr := miniredis.RunT(t)
	c, err := Connect("redis://" + mr.Addr())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	return c
}

type payload struct {
	Name string `json:"name"`
}

func TestGetSet_RoundTrip(t *testing.T) {
	c := newTestClient(t)
	ctx := context.Background()

	if _, ok := Get[payload](ctx, c, "missing"); ok {
		t.Fatal("expected miss on unset key")
	}

	Set(ctx, c, "key", payload{Name: "ticket"}, time.Minute)

	got, ok := Get[payload](ctx, c, "key")
	if !ok {
		t.Fatal("expected hit after Set")
	}
	if got.Name != "ticket" {
		t.Errorf("expected Name %q, got %q", "ticket", got.Name)
	}
}

func TestDelete_InvalidatesKey(t *testing.T) {
	c := newTestClient(t)
	ctx := context.Background()

	Set(ctx, c, "key", payload{Name: "x"}, time.Minute)
	Delete(ctx, c, "key")

	if _, ok := Get[payload](ctx, c, "key"); ok {
		t.Fatal("expected miss after Delete")
	}
}

func TestNilClient_IsNoOp(t *testing.T) {
	var c *Client
	ctx := context.Background()

	Set(ctx, c, "key", payload{Name: "x"}, time.Minute) // must not panic
	if _, ok := Get[payload](ctx, c, "key"); ok {
		t.Fatal("expected nil client to always miss")
	}
	Delete(ctx, c, "key") // must not panic
}

func TestConnect_EmptyURLDisablesCache(t *testing.T) {
	c, err := Connect("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c != nil {
		t.Fatal("expected nil client for empty URL")
	}
}

package tickets

import (
	"context"
	"errors"
	"testing"
)

func newTestService() *Service {
	return NewService(NewMemoryRepository(), nil)
}

func TestCreate_ValidatesRequiredFields(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	_, err := svc.Create(ctx, CreateInput{Title: "", Description: "something"})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty title, got %v", err)
	}

	_, err = svc.Create(ctx, CreateInput{Title: "title", Description: ""})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for empty description, got %v", err)
	}
}

func TestCreate_SetsDefaults(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	ticket, err := svc.Create(ctx, CreateInput{Title: "t", Description: "d", CreatedBy: "user-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ticket.ID == "" {
		t.Fatal("expected ticket to be assigned an ID")
	}
	if ticket.Status != StatusOpen {
		t.Errorf("expected default status %q, got %q", StatusOpen, ticket.Status)
	}
	if ticket.Priority != PriorityMedium {
		t.Errorf("expected default priority %q, got %q", PriorityMedium, ticket.Priority)
	}
}

func TestGet_NotFound(t *testing.T) {
	svc := newTestService()
	_, err := svc.Get(context.Background(), "does-not-exist")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestList_FiltersAndPaginates(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		createdBy := "user-a"
		if i%2 == 0 {
			createdBy = "user-b"
		}
		if _, err := svc.Create(ctx, CreateInput{Title: "t", Description: "d", CreatedBy: createdBy}); err != nil {
			t.Fatalf("setup: unexpected error: %v", err)
		}
	}

	result, err := svc.List(ctx, ListFilter{CreatedBy: "user-a", Page: 1, Limit: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Total != 2 {
		t.Errorf("expected 2 tickets for user-a, got %d", result.Total)
	}

	page1, err := svc.List(ctx, ListFilter{Page: 1, Limit: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page1.Tickets) != 2 {
		t.Errorf("expected page size 2, got %d", len(page1.Tickets))
	}
	if page1.Total != 5 {
		t.Errorf("expected total 5, got %d", page1.Total)
	}
}

func TestUpdate_AppliesPartialChanges(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	ticket, err := svc.Create(ctx, CreateInput{Title: "t", Description: "d"})
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	newPriority := PriorityHigh
	updated, err := svc.Update(ctx, ticket.ID, UpdateInput{Priority: &newPriority})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Priority != PriorityHigh {
		t.Errorf("expected priority %q, got %q", PriorityHigh, updated.Priority)
	}
	if updated.Status != StatusOpen {
		t.Errorf("expected status to remain unchanged (%q), got %q", StatusOpen, updated.Status)
	}
}

func TestDelete_RemovesTicket(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	ticket, err := svc.Create(ctx, CreateInput{Title: "t", Description: "d"})
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	if err := svc.Delete(ctx, ticket.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = svc.Get(ctx, ticket.ID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestSetAIAnalysis_UpdatesPriorityAndAnalysis(t *testing.T) {
	svc := newTestService()
	ctx := context.Background()

	ticket, err := svc.Create(ctx, CreateInput{Title: "t", Description: "d"})
	if err != nil {
		t.Fatalf("setup: unexpected error: %v", err)
	}

	analysis := AIAnalysis{Category: "payment", Sentiment: "negative", Summary: "s", Confidence: 0.9}
	if err := svc.SetAIAnalysis(ctx, ticket.ID, PriorityUrgent, analysis); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := svc.Get(ctx, ticket.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Priority != PriorityUrgent {
		t.Errorf("expected priority %q, got %q", PriorityUrgent, got.Priority)
	}
	if got.AIAnalysis == nil || got.AIAnalysis.Category != "payment" {
		t.Errorf("expected AI analysis to be set, got %+v", got.AIAnalysis)
	}
}

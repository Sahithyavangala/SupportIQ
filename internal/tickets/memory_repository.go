package tickets

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryRepository is an in-memory Repository implementation, useful for
// early development and tests before a real datastore is wired up.
type MemoryRepository struct {
	mu      sync.RWMutex
	tickets map[string]Ticket
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{tickets: make(map[string]Ticket)}
}

func (r *MemoryRepository) Create(ctx context.Context, t *Ticket) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	t.ID = uuid.NewString()
	t.CreatedAt = now
	t.UpdatedAt = now
	r.tickets[t.ID] = *t
	return nil
}

func (r *MemoryRepository) GetByID(ctx context.Context, id string) (*Ticket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tickets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &t, nil
}

func (r *MemoryRepository) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	matched := make([]Ticket, 0, len(r.tickets))
	for _, t := range r.tickets {
		if filter.Status != "" && t.Status != filter.Status {
			continue
		}
		if filter.Priority != "" && t.Priority != filter.Priority {
			continue
		}
		if filter.CreatedBy != "" && t.CreatedBy != filter.CreatedBy {
			continue
		}
		matched = append(matched, t)
	}

	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	total := len(matched)
	start := (filter.Page - 1) * filter.Limit
	if start > total {
		start = total
	}
	end := start + filter.Limit
	if end > total {
		end = total
	}

	return ListResult{
		Tickets: matched[start:end],
		Page:    filter.Page,
		Limit:   filter.Limit,
		Total:   total,
	}, nil
}

func (r *MemoryRepository) Update(ctx context.Context, id string, update UpdateInput) (*Ticket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	t, ok := r.tickets[id]
	if !ok {
		return nil, ErrNotFound
	}

	if update.Status != nil {
		t.Status = *update.Status
	}
	if update.Priority != nil {
		t.Priority = *update.Priority
	}
	if update.AssignedTo != nil {
		t.AssignedTo = *update.AssignedTo
	}
	t.UpdatedAt = time.Now().UTC()

	r.tickets[id] = t
	return &t, nil
}

func (r *MemoryRepository) SetAIAnalysis(ctx context.Context, id string, priority Priority, analysis AIAnalysis) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	t, ok := r.tickets[id]
	if !ok {
		return ErrNotFound
	}

	t.Priority = priority
	t.AIAnalysis = &analysis
	t.UpdatedAt = time.Now().UTC()
	r.tickets[id] = t
	return nil
}

func (r *MemoryRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.tickets[id]; !ok {
		return ErrNotFound
	}
	delete(r.tickets, id)
	return nil
}

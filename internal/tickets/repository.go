package tickets

import "context"

// Repository is the persistence boundary for tickets. Handlers and the
// service layer depend only on this interface, so the storage backend
// (in-memory, MongoDB, ...) can be swapped without touching business logic.
type Repository interface {
	Create(ctx context.Context, t *Ticket) error
	GetByID(ctx context.Context, id string) (*Ticket, error)
	List(ctx context.Context, filter ListFilter) (ListResult, error)
	Update(ctx context.Context, id string, update UpdateInput) (*Ticket, error)
	Delete(ctx context.Context, id string) error

	// SetAIAnalysis records the AI service's prediction for a ticket and
	// applies its recommended priority. Called from the background worker,
	// never directly from an HTTP handler.
	SetAIAnalysis(ctx context.Context, id string, priority Priority, analysis AIAnalysis) error
}

package tickets

import "time"

type Status string

const (
	StatusOpen       Status = "open"
	StatusInProgress Status = "in_progress"
	StatusResolved   Status = "resolved"
	StatusClosed     Status = "closed"
)

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// AIAnalysis holds the AI-generated enrichment for a ticket. Populated
// asynchronously once the AI service integration lands.
type AIAnalysis struct {
	Category   string  `json:"category,omitempty" bson:"category,omitempty"`
	Sentiment  string  `json:"sentiment,omitempty" bson:"sentiment,omitempty"`
	Summary    string  `json:"summary,omitempty" bson:"summary,omitempty"`
	Confidence float64 `json:"confidence,omitempty" bson:"confidence,omitempty"`
}

type Ticket struct {
	ID          string      `json:"id" bson:"_id,omitempty"`
	Title       string      `json:"title" bson:"title"`
	Description string      `json:"description" bson:"description"`
	Category    string      `json:"category" bson:"category"`
	Status      Status      `json:"status" bson:"status"`
	Priority    Priority    `json:"priority" bson:"priority"`
	CreatedBy   string      `json:"createdBy" bson:"createdBy"`
	AssignedTo  string      `json:"assignedTo,omitempty" bson:"assignedTo,omitempty"`
	AIAnalysis  *AIAnalysis `json:"aiAnalysis,omitempty" bson:"aiAnalysis,omitempty"`
	CreatedAt   time.Time   `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt" bson:"updatedAt"`
}

// CreateInput is the payload accepted when a client creates a ticket.
type CreateInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	CreatedBy   string `json:"createdBy"`
}

// UpdateInput is the payload accepted when a client patches a ticket.
// Nil fields are left unchanged.
type UpdateInput struct {
	Status     *Status   `json:"status,omitempty"`
	Priority   *Priority `json:"priority,omitempty"`
	AssignedTo *string   `json:"assignedTo,omitempty"`
}

type ListFilter struct {
	Status    Status
	Priority  Priority
	CreatedBy string
	Page      int
	Limit     int
}

type ListResult struct {
	Tickets []Ticket `json:"tickets"`
	Page    int      `json:"page"`
	Limit   int      `json:"limit"`
	Total   int      `json:"total"`
}

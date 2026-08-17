// Package worker runs ticket AI analysis asynchronously: a fixed pool of
// goroutines pulls jobs off a channel, calls the AI service, and writes the
// result back to MongoDB. Ticket creation returns to the client immediately
// (201) instead of blocking on the AI call.
package worker

import (
	"context"
	"log"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/ai"
	"github.com/Sahithyavangala/SupportIQ/internal/tickets"
)

type job struct {
	ticketID    string
	title       string
	description string
}

type AIPool struct {
	jobs      chan job
	aiClient  *ai.Client
	ticketSvc *tickets.Service
	workers   int
}

func NewAIPool(workers int, aiClient *ai.Client, ticketSvc *tickets.Service) *AIPool {
	return &AIPool{
		jobs:      make(chan job, 100),
		aiClient:  aiClient,
		ticketSvc: ticketSvc,
		workers:   workers,
	}
}

// Start launches the worker goroutines. They run until ctx is canceled and
// the job channel is drained.
func (p *AIPool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		go p.runWorker(ctx, i)
	}
}

// Enqueue is non-blocking: if the queue is full the job is dropped and
// logged rather than stalling the HTTP handler that called it.
func (p *AIPool) Enqueue(ticketID, title, description string) {
	select {
	case p.jobs <- job{ticketID: ticketID, title: title, description: description}:
	default:
		log.Printf("ai worker queue full, dropping analysis for ticket %s", ticketID)
	}
}

func (p *AIPool) runWorker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-p.jobs:
			p.process(ctx, j)
		}
	}
}

func (p *AIPool) process(ctx context.Context, j job) {
	callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	result, err := p.aiClient.Predict(callCtx, ai.PredictRequest{
		Title:       j.title,
		Description: j.description,
	})
	if err != nil {
		log.Printf("ai prediction failed for ticket %s: %v", j.ticketID, err)
		return
	}

	analysis := tickets.AIAnalysis{
		Category:   result.Category,
		Sentiment:  result.Sentiment,
		Summary:    result.Summary,
		Confidence: result.Confidence,
	}

	if err := p.ticketSvc.SetAIAnalysis(callCtx, j.ticketID, tickets.Priority(result.Priority), analysis); err != nil {
		log.Printf("failed to save ai analysis for ticket %s: %v", j.ticketID, err)
	}
}

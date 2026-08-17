package tickets

import (
	"context"
	"strings"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/cache"
)

const ticketCacheTTL = 15 * time.Second

func ticketCacheKey(id string) string {
	return "ticket:" + id
}

type Service struct {
	repo  Repository
	cache *cache.Client
}

func NewService(repo Repository, cacheClient *cache.Client) *Service {
	return &Service{repo: repo, cache: cacheClient}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*Ticket, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Description) == "" {
		return nil, ErrInvalidInput
	}

	t := &Ticket{
		Title:       in.Title,
		Description: in.Description,
		Category:    in.Category,
		CreatedBy:   in.CreatedBy,
		Status:      StatusOpen,
		Priority:    PriorityMedium,
	}

	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Ticket, error) {
	if cached, ok := cache.Get[Ticket](ctx, s.cache, ticketCacheKey(id)); ok {
		return &cached, nil
	}

	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	cache.Set(ctx, s.cache, ticketCacheKey(id), *t, ticketCacheTTL)
	return t, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (ListResult, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}
	// Listing isn't cached: the filter/page combinations are too varied for
	// a simple key scheme to pay off, unlike the single-ticket GET and the
	// analytics summary which are hit repeatedly with the same key.
	return s.repo.List(ctx, filter)
}

func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (*Ticket, error) {
	t, err := s.repo.Update(ctx, id, in)
	if err == nil {
		cache.Delete(ctx, s.cache, ticketCacheKey(id))
	}
	return t, err
}

func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err == nil {
		cache.Delete(ctx, s.cache, ticketCacheKey(id))
	}
	return err
}

func (s *Service) SetAIAnalysis(ctx context.Context, id string, priority Priority, analysis AIAnalysis) error {
	err := s.repo.SetAIAnalysis(ctx, id, priority, analysis)
	if err == nil {
		cache.Delete(ctx, s.cache, ticketCacheKey(id))
	}
	return err
}

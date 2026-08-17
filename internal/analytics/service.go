package analytics

import (
	"context"
	"time"

	"github.com/Sahithyavangala/SupportIQ/internal/cache"
)

const (
	summaryCacheKey = "analytics:summary"
	summaryCacheTTL = 30 * time.Second
)

type Service struct {
	repo  Repository
	cache *cache.Client
}

func NewService(repo Repository, cacheClient *cache.Client) *Service {
	return &Service{repo: repo, cache: cacheClient}
}

// Get serves the analytics summary from cache when available. The
// aggregation behind it scans every ticket, so a short TTL trades a little
// staleness for avoiding that scan on every dashboard load.
func (s *Service) Get(ctx context.Context) (Summary, error) {
	if cached, ok := cache.Get[Summary](ctx, s.cache, summaryCacheKey); ok {
		return cached, nil
	}

	summary, err := s.repo.Summary(ctx)
	if err != nil {
		return Summary{}, err
	}

	cache.Set(ctx, s.cache, summaryCacheKey, summary, summaryCacheTTL)
	return summary, nil
}

package analytics

import "context"

type Repository interface {
	Summary(ctx context.Context) (Summary, error)
}

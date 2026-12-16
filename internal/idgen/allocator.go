package idgen

import (
	"context"
)

type Allocator interface {
	Next(ctx context.Context) (uint64, error)
}

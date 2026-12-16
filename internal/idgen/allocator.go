package idgen

import (
	"context"
	"sync/atomic"
)

type Allocator interface {
	Next(ctx context.Context) (uint64, error)
}

type MemoryAllocator struct {
	current atomic.Uint64
	max     uint64
}

func NewMemoryAllocator(start, max uint64) *MemoryAllocator {
	allocator := &MemoryAllocator{
		max: max,
	}

	if start > 0 {
		allocator.current.Store(start - 1)
	} else {
		allocator.current.Store(^uint64(0))
	}

	return allocator
}

func (a *MemoryAllocator) Next(ctx context.Context) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	for {
		current := a.current.Load()

		var next uint64

		if current == ^uint64(0) {
			next = 0
		} else {
			if current >= a.max {
				return 0, ErrSequenceExhausted
			}

			next = current + 1
		}

		if a.current.CompareAndSwap(current, next) {
			return next, nil
		}

		if err := ctx.Err(); err != nil {
			return 0, err
		}
	}
}

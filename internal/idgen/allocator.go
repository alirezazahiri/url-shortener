package idgen

import (
	"context"
	"fmt"
	"sync"
)

type Allocator interface {
	Next(ctx context.Context) (uint64, error)
}

type RangeManager interface {
	AcquireRange(ctx context.Context, size uint64) (uint64, uint64, error)
}

type RangeAllocator struct {
	mu        sync.Mutex
	manager   RangeManager
	blockSize uint64

	next uint64
	end  uint64
}

func NewRangeAllocator(manager RangeManager, blockSize uint64) (*RangeAllocator, error) {
	if manager == nil {
		return nil, ErrNilRangeManager
	}

	if blockSize == 0 {
		return nil, ErrInvalidRangeSize
	}

	return &RangeAllocator{
		manager:   manager,
		blockSize: blockSize,
	}, nil
}

func (a *RangeAllocator) Next(ctx context.Context) (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.next == 0 || a.next > a.end {
		if err := a.acquireRange(ctx); err != nil {
			return 0, err
		}
	}

	id := a.next
	a.next++

	return id, nil
}

func (a *RangeAllocator) acquireRange(ctx context.Context) error {
	start, end, err := a.manager.AcquireRange(ctx, a.blockSize)
	if err != nil {
		return fmt.Errorf("acquire ID range: %w", err)
	}

	if start == 0 || start > end || end > MaximumID {
		return fmt.Errorf(
			"range manager returned invalid range [%d, %d]",
			start,
			end,
		)
	}

	if end-start+1 != a.blockSize {
		return fmt.Errorf(
			"range manager returned unexpected range size: expected %d, got %d",
			a.blockSize,
			end-start+1,
		)
	}

	a.next = start
	a.end = end

	return nil
}

package idgen

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestMemoryAllocatorSequential(t *testing.T) {
	allocator := NewMemoryAllocator(10, 20)
	ctx := context.Background()

	for expected := uint64(10); expected <= 20; expected++ {
		got, err := allocator.Next(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if got != expected {
			t.Fatalf("expected %d, got %d", expected, got)
		}
	}
}

func TestMemoryAllocatorExhaustion(t *testing.T) {
	allocator := NewMemoryAllocator(10, 11)
	ctx := context.Background()

	_, err := allocator.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = allocator.Next(ctx)
	if err != nil {
		t.Fatal(err)
	}

	_, err = allocator.Next(ctx)
	if !errors.Is(err, ErrSequenceExhausted) {
		t.Fatalf("expected ErrSequenceExhausted, got %v", err)
	}
}

func TestMemoryAllocatorConcurrent(t *testing.T) {
	const (
		goroutines = 100
		perWorker  = 1000
		total      = goroutines * perWorker
	)

	allocator := NewMemoryAllocator(0, total-1)
	ctx := context.Background()

	results := make(chan uint64, total)
	var wg sync.WaitGroup

	for range goroutines {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range perWorker {
				value, err := allocator.Next(ctx)
				if err != nil {
					t.Errorf("Next: %v", err)
					return
				}

				results <- value
			}
		}()
	}

	wg.Wait()
	close(results)

	seen := make(map[uint64]struct{}, total)

	for value := range results {
		if _, exists := seen[value]; exists {
			t.Fatalf("duplicate allocation: %d", value)
		}

		seen[value] = struct{}{}
	}

	if len(seen) != total {
		t.Fatalf("expected %d allocations, got %d", total, len(seen))
	}
}

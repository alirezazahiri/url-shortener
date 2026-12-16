package idgen

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func testGenerator(t *testing.T, start, max uint64) Generator {
	t.Helper()

	allocator := NewMemoryAllocator(start, max)
	codec := NewBase62Codec()
	permutation := testFF1Permutation(t)

	generator := NewGenerator(allocator, codec, permutation)
	return generator
}

func TestGeneratorRoundTrip(t *testing.T) {
	generator := testGenerator(t, 0, 1000)
	ctx := context.Background()

	for expected := uint64(0); expected < 1000; expected++ {
		id, err := generator.Generate(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if len(id) != 7 {
			t.Fatalf("expected 7 characters, got %d", len(id))
		}

		decoded, err := generator.Decode(id)
		if err != nil {
			t.Fatal(err)
		}

		if decoded != expected {
			t.Fatalf("expected %d, got %d", expected, decoded)
		}
	}
}

func TestGeneratorUniqueness(t *testing.T) {
	const total = 100000

	generator := testGenerator(t, 0, total-1)
	ctx := context.Background()

	seen := make(map[string]struct{}, total)

	for range total {
		id, err := generator.Generate(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate ID generated: %s", id)
		}

		seen[id] = struct{}{}
	}

	if len(seen) != total {
		t.Fatalf("expected %d IDs, got %d", total, len(seen))
	}
}

func TestGeneratorConcurrentGeneration(t *testing.T) {
	const (
		goroutines = 100
		perWorker  = 10000
		total      = goroutines * perWorker
	)

	generator := testGenerator(t, 0, total-1)
	ctx := context.Background()

	ids := make(chan string, total)
	errCh := make(chan error, goroutines)

	var wg sync.WaitGroup

	for range goroutines {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for range perWorker {
				id, err := generator.Generate(ctx)
				if err != nil {
					errCh <- err
					return
				}

				ids <- id
			}
		}()
	}

	wg.Wait()
	close(ids)
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}

	seen := make(map[string]struct{}, total)

	for id := range ids {
		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate ID generated: %s", id)
		}

		seen[id] = struct{}{}
	}

	if len(seen) != total {
		t.Fatalf("expected %d IDs, got %d", total, len(seen))
	}
}

func TestGeneratorExhaustion(t *testing.T) {
	generator := testGenerator(t, 0, 1)
	ctx := context.Background()

	for range 2 {
		_, err := generator.Generate(ctx)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := generator.Generate(ctx)

	if errors.Unwrap(err) != ErrSequenceExhausted {
		t.Fatalf("expected ErrSequenceExhausted, got %v", err)
	}
}

func TestGeneratorInvalidDecode(t *testing.T) {
	generator := testGenerator(t, 0, 100)

	_, err := generator.Decode("invalid!")
	if err == nil {
		t.Fatal("expected error")
	}
}

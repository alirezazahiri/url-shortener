package idgen

import (
	"errors"
	"sync"
	"testing"
)

func testFF1Permutation(t *testing.T) *FF1Permutation {
	t.Helper()

	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	tweak := []byte("idgen-test")

	permutation, err := NewFF1Permutation(key, tweak)
	if err != nil {
		t.Fatal(err)
	}

	return permutation
}

func TestFF1PermutationRoundTrip(t *testing.T) {
	permutation := testFF1Permutation(t)
	codec := NewBase62Codec()

	values := []uint64{
		0,
		1,
		61,
		62,
		12345,
		MaximumID / 2,
		MaximumID,
	}

	for _, value := range values {
		original, err := codec.Encode(value)
		if err != nil {
			t.Fatal(err)
		}

		encrypted, err := permutation.Encrypt(original)
		if err != nil {
			t.Fatal(err)
		}

		decrypted, err := permutation.Decrypt(encrypted)
		if err != nil {
			t.Fatal(err)
		}

		if decrypted != original {
			t.Fatalf(
				"round trip failed: original=%q encrypted=%q decrypted=%q",
				original,
				encrypted,
				decrypted,
			)
		}
	}
}

func TestFF1PermutationDeterministic(t *testing.T) {
	permutation := testFF1Permutation(t)

	first, err := permutation.Encrypt("0000001")
	if err != nil {
		t.Fatal(err)
	}

	second, err := permutation.Encrypt("0000001")
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Fatalf("expected deterministic output, got %q and %q", first, second)
	}
}

func TestFF1PermutationPreservesDomain(t *testing.T) {
	permutation := testFF1Permutation(t)

	for value := uint64(0); value < 10000; value++ {
		input, err := NewBase62Codec().Encode(value)
		if err != nil {
			t.Fatal(err)
		}

		output, err := permutation.Encrypt(input)
		if err != nil {
			t.Fatal(err)
		}

		if len(output) != 7 {
			t.Fatalf("expected 7 characters, got %d", len(output))
		}

		if _, err := NewBase62Codec().Decode(output); err != nil {
			t.Fatalf("invalid encrypted output %q: %v", output, err)
		}
	}
}

func TestFF1PermutationInvalidInput(t *testing.T) {
	permutation := testFF1Permutation(t)

	_, err := permutation.Encrypt("invalid!")
	if err == nil {
		t.Fatal("expected error for invalid input")
	}

	_, err = permutation.Decrypt("invalid!")
	if err == nil {
		t.Fatal("expected error for invalid input")
	}
}

func TestFF1PermutationInvalidKey(t *testing.T) {
	_, err := NewFF1Permutation([]byte("short"), nil)
	if err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestFF1PermutationConcurrent(t *testing.T) {
	permutation := testFF1Permutation(t)
	codec := NewBase62Codec()

	const total = 10000

	var wg sync.WaitGroup
	errCh := make(chan error, total)

	for i := range total {
		wg.Add(1)

		go func(value uint64) {
			defer wg.Done()

			input, err := codec.Encode(value)
			if err != nil {
				errCh <- err
				return
			}

			encrypted, err := permutation.Encrypt(input)
			if err != nil {
				errCh <- err
				return
			}

			decrypted, err := permutation.Decrypt(encrypted)
			if err != nil {
				errCh <- err
				return
			}

			if decrypted != input {
				errCh <- errors.New("round trip mismatch")
			}
		}(uint64(i))
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}

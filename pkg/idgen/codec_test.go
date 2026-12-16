package idgen

import (
	"errors"
	"testing"
)

func TestBase62CodecRoundTrip(t *testing.T) {
	codec := NewBase62Codec()

	values := []uint64{
		0,
		1,
		61,
		62,
		63,
		62 * 62,
		62 * 62 * 62,
		MaximumID / 2,
		MaximumID,
	}

	for _, original := range values {
		encoded, err := codec.Encode(original)
		if err != nil {
			t.Fatalf("Encode(%d): %v", original, err)
		}

		if len(encoded) != 7 {
			t.Fatalf("expected length 7, got %d", len(encoded))
		}

		decoded, err := codec.Decode(encoded)
		if err != nil {
			t.Fatalf("Decode(%q): %v", encoded, err)
		}

		if decoded != original {
			t.Fatalf("expected %d, got %d", original, decoded)
		}
	}
}

func TestBase62CodecInvalidInput(t *testing.T) {
	codec := NewBase62Codec()

	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"too short", "abc"},
		{"too long", "abcdefgh"},
		{"invalid character", "abc!def"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := codec.Decode(tt.input)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestBase62CodecOutOfRange(t *testing.T) {
	codec := NewBase62Codec()

	_, err := codec.Encode(MaximumExclusive)
	if !errors.Is(err, ErrValueOutOfRange) {
		t.Fatalf("expected ErrValueOutOfRange, got %v", err)
	}
}

func TestBase62CodecZeroPadding(t *testing.T) {
	codec := NewBase62Codec()

	encoded, err := codec.Encode(0)
	if err != nil {
		t.Fatal(err)
	}

	if encoded != "0000000" {
		t.Fatalf("expected 0000000, got %q", encoded)
	}
}

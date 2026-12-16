package idgen

import (
	"fmt"
	"strings"
)

type Codec interface {
	Encode(value uint64) (string, error)
	Decode(value string) (uint64, error)
}

const (
	Base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	Base62Radix = uint64(62)
	IDLength    = 7

	MaximumExclusive = uint64(3_521_614_606_208)

	MaximumID = MaximumExclusive - 1
)

type Base62Codec struct{}

func NewBase62Codec() *Base62Codec {
	return &Base62Codec{}
}

func (c *Base62Codec) Encode(value uint64) (string, error) {
	if value >= MaximumExclusive {
		return "", ErrValueOutOfRange
	}

	var result [IDLength]byte

	for i := IDLength - 1; i >= 0; i-- {
		digit := value % Base62Radix
		result[i] = Base62Alphabet[digit]
		value /= Base62Radix
	}

	return string(result[:]), nil
}

func (c *Base62Codec) Decode(value string) (uint64, error) {
	if len(value) != IDLength {
		return 0, fmt.Errorf(
			"%w: expected %d characters, got %d",
			ErrInvalidIDLength,
			IDLength,
			len(value),
		)
	}

	var result uint64

	for i := 0; i < len(value); i++ {
		digit := strings.IndexByte(Base62Alphabet, value[i])

		if digit < 0 {
			return 0, fmt.Errorf(
				"%w: %q",
				ErrInvalidCharacter,
				value[i],
			)
		}

		result = result*Base62Radix + uint64(digit)
	}

	if result >= MaximumExclusive {
		return 0, ErrValueOutOfRange
	}

	return result, nil
}

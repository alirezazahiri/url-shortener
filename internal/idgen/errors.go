package idgen

import "errors"

var (
	ErrInvalidID          = errors.New("invalid id")
	ErrInvalidIDLength    = errors.New("invalid id length")
	ErrInvalidCharacter   = errors.New("invalid base62 character")
	ErrValueOutOfRange    = errors.New("value exceeds id domain")
	ErrSequenceExhausted  = errors.New("id sequence exhausted")
	ErrInvalidPermutation = errors.New("invalid permutation output")
	ErrInvalidKey         = errors.New("invalid key")
	ErrInvalidTweak       = errors.New("invalid tweak")
	ErrNilRangeManager    = errors.New("range manager cannot be nil")
	ErrInvalidRangeSize   = errors.New("range size must be greater than zero")
	ErrIDSpaceExhausted   = errors.New("ID space exhausted")
)

package idgen

import (
	"context"
	"fmt"
)

type Generator interface {
	Generate(ctx context.Context) (string, error)
	Decode(id string) (uint64, error)
}

type DefaultGenerator struct {
	allocator   Allocator
	codec       Codec
	permutation Permutation
}

func NewGenerator(
	allocator Allocator,
	codec Codec,
	permutation Permutation,
) *DefaultGenerator {
	return &DefaultGenerator{
		allocator:   allocator,
		codec:       codec,
		permutation: permutation,
	}
}

func (g *DefaultGenerator) Generate(ctx context.Context) (string, error) {
	sequence, err := g.allocator.Next(ctx)
	if err != nil {
		return "", fmt.Errorf("allocate sequence: %w", err)
	}

	encoded, err := g.codec.Encode(sequence)
	if err != nil {
		return "", fmt.Errorf("encode sequence: %w", err)
	}

	result, err := g.permutation.Encrypt(encoded)
	if err != nil {
		return "", fmt.Errorf("encrypt identifier: %w", err)
	}

	if len(result) != IDLength {
		return "", ErrInvalidPermutation
	}

	return result, nil
}

func (g *DefaultGenerator) Decode(id string) (uint64, error) {
	if len(id) != IDLength {
		return 0, ErrInvalidIDLength
	}

	decoded, err := g.permutation.Decrypt(id)
	if err != nil {
		return 0, fmt.Errorf("decrypt identifier: %w", err)
	}

	if len(decoded) != IDLength {
		return 0, ErrInvalidPermutation
	}

	sequence, err := g.codec.Decode(decoded)
	if err != nil {
		return 0, fmt.Errorf("decode identifier: %w", err)
	}

	return sequence, nil
}

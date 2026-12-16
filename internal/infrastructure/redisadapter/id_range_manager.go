package redisadapter

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

const (
	sequenceKey        = "idgen:sequence"
	maximumID   uint64 = 3_521_614_606_207
)

var (
	ErrInvalidRangeSize = errors.New("invalid range size")
	ErrIDSpaceExhausted = errors.New("id space exhausted")
)

type IDRangeManager struct {
	cli *redis.Client
}

func NewIDRangeManager(cli *redis.Client) *IDRangeManager {
	return &IDRangeManager{cli}
}

func (r *IDRangeManager) AcquireRange(
	ctx context.Context,
	size uint64,
) (uint64, uint64, error) {
	if size == 0 {
		return 0, 0, ErrInvalidRangeSize
	}

	current, err := r.cli.Get(ctx, sequenceKey).Uint64()
	if err != nil && !errors.Is(err, redis.Nil) {
		return 0, 0, err
	}

	if size > maximumID-current {
		return 0, 0, ErrIDSpaceExhausted
	}

	end, err := r.cli.IncrBy(ctx, sequenceKey, int64(size)).Result()
	if err != nil {
		return 0, 0, err
	}

	start := uint64(end) - size + 1

	return start, uint64(end), nil
}

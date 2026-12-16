package redisadapter

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

var (
	ErrNotFound = errors.New("not found")
)

type URLRepository struct {
	cli *redis.Client
}

func NewURLRepository(cli *redis.Client) *URLRepository {
	return &URLRepository{cli}
}

func (r *URLRepository) Save(ctx context.Context, id, url string) error {
	return r.cli.Set(ctx, id, url, 0).Err()
}

func (r *URLRepository) Find(ctx context.Context, id string) (string, error) {
	value, err := r.cli.Get(ctx, id).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrNotFound
		}

		return "", err
	}

	return value, nil
}

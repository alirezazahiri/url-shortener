package urlshortenerrepo

import (
	"context"
	"time"
)

type Repository interface {
	Save(ctx context.Context, id, url string, exp time.Duration) error
	Find(ctx context.Context, id string) (string, error)
}

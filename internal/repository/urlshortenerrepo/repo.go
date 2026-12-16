package urlshortenerrepo

import "context"

type Repository interface {
	Save(ctx context.Context, id, url string) error
	Find(ctx context.Context, id string) (string, error)
}

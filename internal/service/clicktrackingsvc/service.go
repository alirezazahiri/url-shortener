package clicktrackingsvc

import (
	"context"

	"url-shortener/internal/domain/click"
)

type Repository interface {
	Save(ctx context.Context, event click.Event) error

	CountByShortCode(
		ctx context.Context,
		shortCode string,
	) (uint64, error)
}

type Publisher interface {
	Publish(ctx context.Context, event click.Event) error
}

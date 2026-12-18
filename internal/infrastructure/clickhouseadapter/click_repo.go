package clickhouseadapter

import (
	"context"
	"errors"
	"fmt"

	"url-shortener/internal/domain/click"
)

func (a *Adapter) Save(
	ctx context.Context,
	event click.Event,
) error {
	if event.ID == "" {
		return errors.New("click event ID cannot be empty")
	}

	if event.ShortCode == "" {
		return errors.New("short code cannot be empty")
	}

	if event.OccurredAt.IsZero() {
		return errors.New("click event timestamp cannot be zero")
	}

	const query = `
        INSERT INTO click_events
        (
            event_id,
            short_code,
            occurred_at,
            visitor_id
        )
        VALUES (
            toUUID(?),
            ?,
            ?,
            ?
        )
    `

	err := a.conn.Exec(
		ctx,
		query,
		event.ID,
		event.ShortCode,
		event.OccurredAt.UTC(),
		event.VisitorID,
	)
	if err != nil {
		return fmt.Errorf("insert click event: %w", err)
	}

	return nil
}

func (a *Adapter) CountByShortCode(
	ctx context.Context,
	shortCode string,
) (uint64, error) {
	const query = `
        SELECT uniqExact(event_id)
        FROM click_events
        WHERE short_code = ?
    `

	var count uint64

	err := a.conn.QueryRow(
		ctx,
		query,
		shortCode,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count click events: %w", err)
	}

	return count, nil
}

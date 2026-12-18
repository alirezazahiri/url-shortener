package clicktrackingsvc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"url-shortener/internal/domain/click"

	"github.com/google/uuid"
)

func NewEventHandler(
	repository Repository,
) func(context.Context, []byte) error {
	return func(
		ctx context.Context,
		body []byte,
	) error {
		var event click.Event

		if err := json.Unmarshal(body, &event); err != nil {
			return InvalidEvent(
				fmt.Errorf("decode click event: %w", err),
			)
		}

		if event.ID == "" {
			return InvalidEvent(
				errors.New("click event ID is required"),
			)
		}

		if event.ShortCode == "" {
			return InvalidEvent(
				errors.New("click event short code is required"),
			)
		}

		if event.OccurredAt.IsZero() {
			return InvalidEvent(
				errors.New("click event timestamp is required"),
			)
		}

		if _, err := uuid.Parse(event.ID); err != nil {
			return InvalidEvent(
				fmt.Errorf("invalid event ID: %w", err),
			)
		}

		if err := repository.Save(ctx, event); err != nil {
			return fmt.Errorf(
				"persist click event %s: %w",
				event.ID,
				err,
			)
		}

		return nil
	}
}

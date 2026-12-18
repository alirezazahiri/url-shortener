package click

import "time"

type Event struct {
	ID         string    `json:"id"`
	ShortCode  string    `json:"short_code"`
	OccurredAt time.Time `json:"occurred_at"`
	VisitorID  string    `json:"visitor_id,omitempty"`
}

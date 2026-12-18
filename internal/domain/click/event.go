package click

import "time"

type Event struct {
	ID         string
	ShortCode  string
	OccurredAt time.Time
	VisitorID  string
}

package clickhouseadapter

import "context"

func (a *Adapter) EnsureSchema(ctx context.Context) error {
	const query = `
        CREATE TABLE IF NOT EXISTS click_events
        (
            event_id UUID,
            short_code String,
            occurred_at DateTime64(3, 'UTC'),
            visitor_id String DEFAULT ''
        )
        ENGINE = MergeTree
        PARTITION BY toYYYYMM(occurred_at)
        ORDER BY (short_code, occurred_at, event_id)
    `

	return a.conn.Exec(ctx, query)
}

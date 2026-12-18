package clickhouseadapter

import (
	"context"
	"time"
	"url-shortener/internal/config"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type Adapter struct {
	conn clickhouse.Conn
}

func New(
	ctx context.Context,
	cfg config.ClickhouseConfig,
) (*Adapter, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.Address},

		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},

		DialTimeout: 5 * time.Second,

		MaxOpenConns: 5,
		MaxIdleConns: 5,

		ConnMaxLifetime: time.Hour,
	})
	if err != nil {
		return nil, err
	}

	if err := conn.Ping(ctx); err != nil {
		conn.Close()
		return nil, err
	}

	return &Adapter{
		conn: conn,
	}, nil
}

func (a *Adapter) Close() error {
	return a.conn.Close()
}

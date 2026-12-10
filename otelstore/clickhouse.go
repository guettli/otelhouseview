package otelstore

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/ClickHouse/clickhouse-go/v2" // registers the "clickhouse" driver with database/sql
)

// ClickHouseStore is a read-only Store implementation over a ClickHouse
// connection. It never writes: the Collector owns ingestion and schema
// creation.
type ClickHouseStore struct {
	db *sql.DB
}

// OpenClickHouse dials dsn and returns a ClickHouseStore. The DSN is the
// standard clickhouse-go connection string, e.g.
// "clickhouse://user:pass@host:9000/otel?dial_timeout=10s".
//
// The DSN's identity is the tenancy boundary — see the package doc. Pass a
// DSN already scoped to one tenant's read-only user.
func OpenClickHouse(ctx context.Context, dsn string) (*ClickHouseStore, error) {
	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return nil, fmt.Errorf("otelstore: open clickhouse: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("otelstore: ping clickhouse: %w", err)
	}
	return &ClickHouseStore{db: db}, nil
}

// DB exposes the underlying handle so callers can run their own read-only
// queries against the same connection — e.g. aggregating their own metrics out
// of otel_metrics_sum — without this package having to know about them. The
// returned handle is owned by the store; do not close it.
func (c *ClickHouseStore) DB() *sql.DB { return c.db }

// Close implements Store.
func (c *ClickHouseStore) Close() error {
	if c == nil || c.db == nil {
		return nil
	}
	return c.db.Close()
}

// Compile-time check that ClickHouseStore satisfies Store.
var _ Store = (*ClickHouseStore)(nil)

package otelstore

import (
	"context"
	"testing"
	"time"
)

func TestOpenClickHouseInvalidDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if s, err := OpenClickHouse(ctx, "not-a-dsn://"); err == nil {
		_ = s.Close()
		t.Fatal("OpenClickHouse with an invalid DSN returned no error")
	}
}

func TestCloseIsNilSafe(t *testing.T) {
	var c *ClickHouseStore
	if err := c.Close(); err != nil {
		t.Fatalf("nil ClickHouseStore.Close() = %v, want nil", err)
	}
	if err := NewMemoryStore().Close(); err != nil {
		t.Fatalf("MemoryStore.Close() = %v, want nil", err)
	}
}

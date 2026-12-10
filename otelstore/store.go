// Package otelstore is a read-only ClickHouse connection helper for
// OpenTelemetry data stored by the upstream opentelemetry-collector-contrib
// clickhouseexporter (stock schema).
//
// It used to expose typed trace reads (GetTrace, ListTraces) over the
// exporter's otel_traces table. Traces are no longer collected and that table
// is gone, so those reads were removed. What is left is the connection itself:
// callers run their own read-only queries through ClickHouseStore.DB().
//
// The package exposes one interface — Store — and two implementations:
//
//   - ClickHouseStore wraps a read-only ClickHouse connection. Writes are
//     owned by the Collector; this package never issues DDL or INSERT.
//   - MemoryStore is the in-process test fallback.
//
// # Tenancy
//
// This package is deliberately tenant-blind. In a multi-tenant deployment the
// isolation boundary is the ClickHouse identity in the DSN: the otelhouse
// gateway stamps ResourceAttributes['tenant'] on every record at write time,
// and reads are constrained by a ClickHouse row policy bound to a per-tenant
// read-only user. Callers therefore pass a DSN that is already scoped to one
// tenant, and no query here adds a tenant predicate. Do not add one: a filter
// in Go would look like a security boundary without being one.
package otelstore

// Store is a compatibility shim. It used to carry the trace reads (GetTrace,
// ListTraces); those were removed with traces, and it is kept only so
// importers that hold an otelstore.Store field keep compiling. New code should
// use *ClickHouseStore and its DB() directly. Writes are out of scope: the
// Collector lands data into ClickHouse directly.
type Store interface {
	// Close releases any underlying resources. Safe to call multiple times.
	Close() error
}

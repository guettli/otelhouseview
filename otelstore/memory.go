package otelstore

// MemoryStore is the test fallback used when no ClickHouse backend is
// configured. It holds no data.
type MemoryStore struct{}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore { return &MemoryStore{} }

// Close implements Store.
func (m *MemoryStore) Close() error { return nil }

var _ Store = (*MemoryStore)(nil)

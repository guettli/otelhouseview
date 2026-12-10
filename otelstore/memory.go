package otelstore

// MemoryStore is a compatibility shim: the former in-memory trace fake, kept
// (with no data and no methods beyond Close) only so importers that construct
// one as a Store in tests keep compiling.
type MemoryStore struct{}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore { return &MemoryStore{} }

// Close implements Store.
func (m *MemoryStore) Close() error { return nil }

var _ Store = (*MemoryStore)(nil)

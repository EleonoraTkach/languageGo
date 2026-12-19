package service

import "sync/atomic"

type cacheMetrics struct {
	hits        atomic.Uint64
	misses      atomic.Uint64
	readErrors  atomic.Uint64
	writeErrors atomic.Uint64
}

type CacheMetricsSnapshot struct {
	Hits        uint64 `json:"hits"`
	Misses      uint64 `json:"misses"`
	ReadErrors  uint64 `json:"read_errors"`
	WriteErrors uint64 `json:"write_errors"`
}

func (m *cacheMetrics) Snapshot() CacheMetricsSnapshot {
	return CacheMetricsSnapshot{
		Hits:        m.hits.Load(),
		Misses:      m.misses.Load(),
		ReadErrors:  m.readErrors.Load(),
		WriteErrors: m.writeErrors.Load(),
	}
}

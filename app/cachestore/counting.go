// Package cachestore holds the help desk's own cache driver (episode 72).
package cachestore

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/samehelhawary/golara-framework/cache"
)

// Driver is the name of the driver in the configuration:
//
//	"cache.stores.counted": {"driver": "counting", "store": "redis"}
const Driver = "counting"

// Counting is a cache store around another one: it counts how often a
// read finds its value (a hit) and how often it doesn't (a miss), and
// passes everything to the store inside.
type Counting struct {
	cache.LockStore
	hits, misses atomic.Int64
	since        time.Time
}

// Get reads a value, and counts a hit or a miss.
func (s *Counting) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, ok, err := s.LockStore.Get(ctx, key)
	s.count(ok, err, 1)
	return v, ok, err
}

// Many reads several values: each one found is a hit, the others misses.
func (s *Counting) Many(ctx context.Context, keys []string) (map[string][]byte, error) {
	found, err := s.LockStore.Many(ctx, keys)
	if err == nil {
		s.hits.Add(int64(len(found)))
		s.misses.Add(int64(len(keys) - len(found)))
	}
	return found, err
}

func (s *Counting) count(ok bool, err error, n int64) {
	switch {
	case err != nil:
	case ok:
		s.hits.Add(n)
	default:
		s.misses.Add(n)
	}
}

// Stats are the hits and the misses since the store was made, when the
// process started: each process (the app, the worker) counts its own.
type Stats struct {
	Hits   int64     `json:"hits"`
	Misses int64     `json:"misses"`
	Since  time.Time `json:"since"`
}

// Stats returns the counts.
func (s *Counting) Stats() Stats {
	return Stats{Hits: s.hits.Load(), Misses: s.misses.Load(), Since: s.since}
}

// Register adds the driver to the cache manager. The store inside is
// another store of the configuration, named by "store".
func Register(m *cache.Manager) {
	m.Extend(Driver, func(m *cache.Manager, name string, cfg map[string]any) (cache.LockStore, error) {
		inner, _ := cfg["store"].(string)
		if inner == "" || inner == name {
			return nil, fmt.Errorf("cache store [%s]: \"store\" must name another store", name)
		}
		s, err := m.Store(inner)
		if err != nil {
			return nil, err
		}
		// Embedding passes on only the methods of cache.LockStore: a store
		// with tags (Redis, memory) keeps them only through TagSet below.
		if tags, ok := s.(cache.TagStore); ok {
			return &countingTags{Counting: &Counting{LockStore: s, since: time.Now()}, tags: tags}, nil
		}
		return &Counting{LockStore: s, since: time.Now()}, nil
	})
}

// countingTags is a Counting store around a store with tags.
type countingTags struct {
	*Counting
	tags cache.TagStore
}

// TagSet passes the tags to the store inside.
func (s *countingTags) TagSet(names []string) cache.TagSet { return s.tags.TagSet(names) }

// Of returns the Counting store of a cache store, if it is one.
func Of(s cache.Store) (*Counting, bool) {
	switch c := s.(type) {
	case *Counting:
		return c, true
	case *countingTags:
		return c.Counting, true
	}
	return nil, false
}

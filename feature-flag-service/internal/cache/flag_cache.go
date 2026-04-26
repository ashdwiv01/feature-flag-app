package cache

import (
	"feature-flag-service/internal/model"
	"sync"
	"time"
)

type entry struct {
	flags     []model.FeatureFlag
	fetchedAt time.Time
}

type FlagCache struct {
	mu    sync.RWMutex 		// protects concurrent access to the cache
	data  map[string]entry	// Actual cache storage: environment -> cached flags and timestamp
	ttl   time.Duration		// Duration after which cached data is considered stale and should be refreshed
	stale time.Duration		// Duration after which cached data is considered stale but still usable
	nowFn func() time.Time	// Function to get current time, allows for easier testing
}

func NewFlagCache(ttl time.Duration, stale time.Duration) *FlagCache {
	return &FlagCache{
		data:  make(map[string]entry),
		ttl:   ttl,
		stale: stale,
		nowFn: time.Now,
	}
}

func (c *FlagCache) GetFresh(environment string) ([]model.FeatureFlag, bool) {
	c.mu.RLock()
	e, ok := c.data[environment]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	// If the data is too old, consider it stale and return false
	if c.nowFn().Sub(e.fetchedAt) > c.ttl {
		return nil, false
	}

	return cloneFlags(e.flags), true
}

func (c *FlagCache) GetStale(environment string) ([]model.FeatureFlag, bool) {
	c.mu.RLock()
	e, ok := c.data[environment]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	// If the data is too old, consider it stale and return false
	if c.nowFn().Sub(e.fetchedAt) > c.stale {
		return nil, false
	}

	return cloneFlags(e.flags), true
}

// Set updates the cache for a given environment with the provided flags and resets the fetched timestamp
// Set is called when new data is fetched from the database or when a flag is created/updated, ensuring that the cache remains fresh
func (c *FlagCache) Set(environment string, flags []model.FeatureFlag) {
	c.mu.Lock()
	c.data[environment] = entry{
		flags:     cloneFlags(flags),
		fetchedAt: c.nowFn(),
	}
	c.mu.Unlock()
}

func (c *FlagCache) Invalidate(environment string) {
	c.mu.Lock()
	delete(c.data, environment)
	c.mu.Unlock()
}

func cloneFlags(in []model.FeatureFlag) []model.FeatureFlag {
	if len(in) == 0 {
		return []model.FeatureFlag{}
	}
	// Create a new slice and copy the contents to avoid unintended mutations
	out := make([]model.FeatureFlag, len(in))
	// Since FeatureFlag is a struct with only value types, a simple copy is sufficient
	copy(out, in)
	return out
}

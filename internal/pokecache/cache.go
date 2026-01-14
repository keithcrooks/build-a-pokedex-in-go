package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	createdAt time.Time
	value     []byte
}

type Cache struct {
	values map[string]CacheEntry
	mux    sync.Mutex
}

func (c *Cache) Add(key string, value []byte) {
	entry := CacheEntry{
		createdAt: time.Now(),
		value:     value,
	}

	c.mux.Lock()
	c.values[key] = entry
	c.mux.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	entry, exists := c.values[key]
	c.mux.Unlock()
	if !exists {
		return nil, false
	}
	return entry.value, true
}

func (c *Cache) ReapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mux.Lock()
		for key, entry := range c.values {
			if time.Since(entry.createdAt) > interval {
				delete(c.values, key)
			}
		}
		c.mux.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		values: make(map[string]CacheEntry),
		mux:    sync.Mutex{},
	}
	go cache.ReapLoop(interval)
	return &cache
}

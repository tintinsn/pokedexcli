package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	Val       []byte
	CreatedAt time.Time
}

type Cache struct {
	Entries map[string]cacheEntry
	Mu      sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		Entries: make(map[string]cacheEntry),
		Mu:      sync.Mutex{},
	}

	go cache.reapLoop(interval)
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	item := cacheEntry{
		Val:       val,
		CreatedAt: time.Now(),
	}

	c.Entries[key] = item

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	entry, exists := c.Entries[key]
	if exists {
		return entry.Val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for range ticker.C {
		c.Mu.Lock()
		for key, val := range c.Entries {
			elapsed := time.Since(val.CreatedAt)
			if elapsed > interval {
				delete(c.Entries, key)
			}
		}
		c.Mu.Unlock()
	}

}

package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cacheEntries map[string]CacheEntry
	mutex        sync.Mutex
	interval     time.Duration
}

func (c *Cache) Add(key string, val []byte) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.cacheEntries[key] = CacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	cacheEntry, exists := c.cacheEntries[key]
	return cacheEntry.val, exists
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mutex.Lock()

		for key, cacheEntry := range c.cacheEntries {
			if time.Since(cacheEntry.createdAt) > c.interval {
				delete(c.cacheEntries, key)
			}
		}

		c.mutex.Unlock()
	}
}

func NewCache(interval time.Duration) *Cache {
	c := Cache{
		cacheEntries: make(map[string]CacheEntry),
		interval:     interval,
	}
	go c.reapLoop()
	return &c
}

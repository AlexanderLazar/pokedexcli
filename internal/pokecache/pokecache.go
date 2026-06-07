package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	DataCache map[string]cacheEntry
	interval  time.Duration
	mu        sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	Val       []byte
}

func NewCache(interval time.Duration) *Cache {
	newC := &Cache{DataCache: make(map[string]cacheEntry), interval: interval}
	go newC.ReapLoop()
	return newC
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.DataCache[key] = cacheEntry{createdAt: time.Now(), Val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.DataCache[key]
	if !ok {
		return nil, ok
	}
	return val.Val, ok
}

func (c *Cache) ReapLoop() {
	tick := time.NewTicker(c.interval)
	// defer tick.Stop()
	for {
		tock := <-tick.C
		c.mu.Lock()
		for key, entry := range c.DataCache {
			if time.Time.Sub(tock, entry.createdAt) > c.interval {
				delete(c.DataCache, key)
			}
		}
		c.mu.Unlock()
	}
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrMiss means the key was never stored.
var ErrMiss = errors.New("cache miss")

// ErrExpired means the key was stored but its TTL has passed.
var ErrExpired = errors.New("cache entry expired")

// Entry is one cached JSON response plus its bookkeeping.
type Entry struct {
	Key       string    `json:"key"`
	URL       string    `json:"url"`
	Status    int       `json:"status"`
	Body      []byte    `json:"body"`
	StoredAt  time.Time `json:"stored_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// KeyFor turns a request method and URL into a stable cache key.
func KeyFor(method, url string) string {
	sum := sha256.Sum256([]byte(method + " " + url))
	return hex.EncodeToString(sum[:])
}

// Cache keeps entries in memory and evicts them once their TTL passes.
type Cache struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	entries map[string]*Entry
}

// NewCache returns an empty cache; a non-positive ttl is clamped to a minute.
func NewCache(ttl time.Duration) *Cache {
	if ttl <= 0 {
		ttl = time.Minute
	}
	return &Cache{ttl: ttl, now: time.Now, entries: make(map[string]*Entry)}
}

// TTL reports the lifetime applied to newly stored entries.
func (c *Cache) TTL() time.Duration {
	return c.ttl
}

// Put stores a response body and stamps its expiry from the cache TTL.
func (c *Cache) Put(key, url string, status int, body []byte) *Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	entry := &Entry{
		Key:       key,
		URL:       url,
		Status:    status,
		Body:      body,
		StoredAt:  now,
		ExpiresAt: now.Add(c.ttl),
	}
	c.entries[key] = entry
	return entry
}

// Restore inserts an entry read from disk without refreshing its expiry.
func (c *Cache) Restore(entry Entry) {
	if entry.Key == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	copied := entry
	c.entries[entry.Key] = &copied
}

// Get returns a live entry, ErrMiss when absent and ErrExpired when stale.
func (c *Cache) Get(key string) (*Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, ErrMiss
	}
	if !c.now().Before(entry.ExpiresAt) {
		return nil, ErrExpired
	}
	return entry, nil
}

// Evict removes stale entries and reports how many it dropped.
func (c *Cache) Evict() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	dropped := 0
	for key, entry := range c.entries {
		if !now.Before(entry.ExpiresAt) {
			delete(c.entries, key)
			dropped++
		}
	}
	return dropped
}

// Len counts stored entries, expired ones included.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Snapshot copies every entry and sorts them by expiry, soonest first.
func (c *Cache) Snapshot() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Entry, 0, len(c.entries))
	for _, entry := range c.entries {
		out = append(out, *entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ExpiresAt.Equal(out[j].ExpiresAt) {
			return out[i].Key < out[j].Key
		}
		return out[i].ExpiresAt.Before(out[j].ExpiresAt)
	})
	return out
}

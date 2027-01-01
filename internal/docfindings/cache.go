package docfindings

import (
	"sync"

	"github.com/donaldgifford/docz/v3/pkg/doczcore/finding"
)

// Cache remembers a document's findings by a key the caller builds from
// what they depend on: the document's content hash, its type and path, and
// the repository's configuration. Checking a large document costs several
// times what laying it out does, and a stored document is read far more
// often than it changes.
//
// It is bounded by count and forgets everything when full: an entry is
// cheap to recompute and a document that is being read comes straight
// back. The zero Cache is not usable; build one with NewCache.
type Cache struct {
	mu      sync.Mutex
	entries map[string][]finding.Finding
	limit   int
}

// NewCache returns a cache that holds at most limit documents' findings.
func NewCache(limit int) *Cache {
	return &Cache{entries: make(map[string][]finding.Finding), limit: limit}
}

// Get returns the findings stored under key, computing and storing them
// when there are none. The slice is shared: a caller reads it and does
// not change it.
func (c *Cache) Get(key string, compute func() []finding.Finding) []finding.Finding {
	c.mu.Lock()
	found, ok := c.entries[key]
	c.mu.Unlock()

	if ok {
		return found
	}

	// Computed outside the lock: two requests for one new document both
	// compute it, which costs a little work and never a wrong answer.
	found = compute()

	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.limit {
		clear(c.entries)
	}

	c.entries[key] = found

	return found
}

// Len is how many documents' findings are held.
func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return len(c.entries)
}

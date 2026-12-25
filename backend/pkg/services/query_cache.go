package services

import (
	"container/list"
	"sync"
)

type queryCacheEntry struct {
	key string
	vec []float32
}

// queryEmbeddingCache is a bounded thread-safe LRU cache for query embeddings,
// keyed by (modelID, prefixedQuery). It avoids re-running ONNX inference—and
// avoids waking up Eco-Mode-unloaded models—when queries repeat.
type queryEmbeddingCache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*list.Element
	order    *list.List // front = most recently used
}

func newQueryEmbeddingCache(capacity int) *queryEmbeddingCache {
	if capacity <= 0 {
		capacity = 64
	}
	return &queryEmbeddingCache{
		capacity: capacity,
		items:    make(map[string]*list.Element, capacity),
		order:    list.New(),
	}
}

func (c *queryEmbeddingCache) key(modelID, query string) string {
	return modelID + "\x00" + query
}

func (c *queryEmbeddingCache) Get(modelID, query string) ([]float32, bool) {
	if c == nil {
		return nil, false
	}
	k := c.key(modelID, query)
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[k]; ok {
		c.order.MoveToFront(elem)
		vec := elem.Value.(*queryCacheEntry).vec
		out := make([]float32, len(vec))
		copy(out, vec)
		return out, true
	}
	return nil, false
}

func (c *queryEmbeddingCache) Put(modelID, query string, vec []float32) {
	if c == nil || len(vec) == 0 {
		return
	}
	k := c.key(modelID, query)
	stored := make([]float32, len(vec))
	copy(stored, vec)

	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[k]; ok {
		c.order.MoveToFront(elem)
		elem.Value.(*queryCacheEntry).vec = stored
		return
	}

	if c.order.Len() >= c.capacity {
		if oldest := c.order.Back(); oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*queryCacheEntry).key)
		}
	}

	elem := c.order.PushFront(&queryCacheEntry{key: k, vec: stored})
	c.items[k] = elem
}

package cache

import (
	"container/list"
	"sync"
	"time"
)

type EvictionPolicy int

const (
	PolicyLRU EvictionPolicy = iota
	PolicyLFU
)

type entry struct {
	key   string
	value []byte
	expAt int64 // unix ms, 0 means no ttl
	// LRU
	lruElem *list.Element
	// LFU
	freq       int
	lastAccess int64
}

type Cache struct {
	mutex     sync.RWMutex
	maxItems  int
	policy    EvictionPolicy
	items     map[string]*entry
	lruList   *list.List
	// LFU support: frequency map to LRU within same freq for O(1) demotion/promotion would be complex.
	// For simplicity and performance balance, we track integer freq and periodically age.
}

func New(maxItems int, policy EvictionPolicy) *Cache {
	if maxItems <= 0 {
		maxItems = 10000
	}
	return &Cache{
		maxItems: maxItems,
		policy:   policy,
		items:    make(map[string]*entry),
		lruList:  list.New(),
	}
}

func nowMs() int64 { return time.Now().UnixNano() / int64(time.Millisecond) }

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if e.expAt > 0 && e.expAt <= nowMs() {
		c.removeEntry(e)
		delete(c.items, key)
		return nil, false
	}
	// touch
	c.touch(e)
	return e.value, true
}

func (c *Cache) Set(key string, value []byte, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	e, ok := c.items[key]
	if ok {
		e.value = append([]byte(nil), value...)
		if ttl > 0 {
			e.expAt = nowMs() + int64(ttl/time.Millisecond)
		} else {
			e.expAt = 0
		}
		c.touch(e)
		return
	}
	e = &entry{key: key, value: append([]byte(nil), value...)}
	if ttl > 0 {
		e.expAt = nowMs() + int64(ttl/time.Millisecond)
	}
	c.items[key] = e
	// add to policy structures
	if c.policy == PolicyLRU {
		e.lruElem = c.lruList.PushFront(e)
	} else {
		e.freq = 1
		e.lastAccess = nowMs()
	}
	// evict if needed
	c.evictIfNeeded()
}

func (c *Cache) Delete(key string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	e, ok := c.items[key]
	if !ok {
		return false
	}
	c.removeEntry(e)
	delete(c.items, key)
	return true
}

func (c *Cache) touch(e *entry) {
	if c.policy == PolicyLRU {
		if e.lruElem != nil {
			c.lruList.MoveToFront(e.lruElem)
		} else {
			e.lruElem = c.lruList.PushFront(e)
		}
	} else {
		e.freq++
		e.lastAccess = nowMs()
	}
}

func (c *Cache) removeEntry(e *entry) {
	if c.policy == PolicyLRU {
		if e.lruElem != nil {
			c.lruList.Remove(e.lruElem)
			e.lruElem = nil
		}
	}
}

func (c *Cache) evictIfNeeded() {
	for len(c.items) > c.maxItems {
		if c.policy == PolicyLRU {
			back := c.lruList.Back()
			if back == nil {
				return
			}
			e := back.Value.(*entry)
			c.lruList.Remove(back)
			delete(c.items, e.key)
		} else { // LFU: find minimal freq, tie-breaker oldest lastAccess
			var victim *entry
			for _, e := range c.items {
				if victim == nil || e.freq < victim.freq || (e.freq == victim.freq && e.lastAccess < victim.lastAccess) {
					victim = e
				}
			}
			if victim == nil {
				return
			}
			delete(c.items, victim.key)
		}
	}
}

// Size returns number of items.
func (c *Cache) Size() int {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return len(c.items)
}

// MemoryUsage is approximate bytes for values stored.
func (c *Cache) MemoryUsage() int64 {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	var sum int64
	for _, e := range c.items {
		sum += int64(len(e.value))
	}
	return sum
}



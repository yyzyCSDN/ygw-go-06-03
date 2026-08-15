package tileasm

import (
	"sort"
	"strconv"
	"strings"
	"sync"
)

type ResultCache struct {
	mu      sync.RWMutex
	results map[string]Result
}

func NewResultCache() *ResultCache {
	return &ResultCache{results: make(map[string]Result)}
}

func CacheKey(request Request) string {
	// Sort a copy so the caller's request.TileIDs — which records the order in
	// which the user selected tiles — is left untouched. The backing array of
	// the slice is shared with the caller, so an in-place sort would mutate it.
	ids := append([]string(nil), request.TileIDs...)
	sort.Strings(ids)
	return strconv.Itoa(request.Canvas.Width) + "x" + strconv.Itoa(request.Canvas.Height) + ":" + strings.Join(ids, ",")
}

func (c *ResultCache) Get(key string) (Result, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result, ok := c.results[key]
	return result.Clone(), ok
}

func (c *ResultCache) Put(key string, result Result) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results[key] = result.Clone()
}

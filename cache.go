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
	request = request.Clone()
	sort.Strings(request.TileIDs)
	return strconv.Itoa(request.Canvas.Width) + "x" + strconv.Itoa(request.Canvas.Height) + ":" + strings.Join(request.TileIDs, ",")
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

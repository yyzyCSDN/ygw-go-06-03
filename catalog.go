package tileasm

import (
	"context"
	"sort"
	"sync"
)

type Catalog interface {
	Get(context.Context, string) (Tile, error)
}

type MemoryCatalog struct {
	mu    sync.RWMutex
	tiles map[string]Tile
}

func NewMemoryCatalog() *MemoryCatalog {
	return &MemoryCatalog{tiles: make(map[string]Tile)}
}

func (c *MemoryCatalog) Put(tile Tile) error {
	if err := ValidateTile(tile); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tiles[tile.ID] = tile.Clone()
	return nil
}

func (c *MemoryCatalog) Get(ctx context.Context, id string) (Tile, error) {
	if err := ctx.Err(); err != nil {
		return Tile{}, err
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	tile, exists := c.tiles[id]
	if !exists {
		return Tile{}, ErrTileNotFound
	}
	return tile.Clone(), nil
}

func (c *MemoryCatalog) IDs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ids := make([]string, 0, len(c.tiles))
	for id := range c.tiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

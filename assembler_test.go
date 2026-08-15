package tileasm

import (
	"context"
	"reflect"
	"testing"
)

func TestAssemblerBuildsRowMajorImageAndCachesCopies(t *testing.T) {
	catalog := NewMemoryCatalog()
	tiles := []Tile{
		{ID: "top", Bounds: Rect{Width: 2, Height: 1}, Pixels: []byte{1, 2}},
		{ID: "bottom", Bounds: Rect{Y: 1, Width: 2, Height: 1}, Pixels: []byte{3, 4}},
	}
	for _, tile := range tiles {
		if err := catalog.Put(tile); err != nil {
			t.Fatal(err)
		}
	}
	service, err := NewService(catalog)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"bottom", "top"}}
	first, err := service.Assemble(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first.Image.Pixels, []byte{1, 2, 3, 4}) {
		t.Fatalf("unexpected pixels: %v", first.Image.Pixels)
	}
	first.Image.Pixels[0] = 99
	second, err := service.Assemble(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if second.Image.Pixels[0] != 1 {
		t.Fatalf("cached image was mutated through caller: %v", second.Image.Pixels)
	}
}

// countingCatalog wraps a Catalog and records how many Get calls reach the
// underlying store, which lets a test distinguish a cache hit (no new Get
// calls) from a cache miss (assembling again).
type countingCatalog struct {
	inner Catalog
	gets  int
}

func (c *countingCatalog) Get(ctx context.Context, id string) (Tile, error) {
	c.gets++
	return c.inner.Get(ctx, id)
}

func twoRowTileCatalog(t *testing.T) *MemoryCatalog {
	t.Helper()
	catalog := NewMemoryCatalog()
	tiles := []Tile{
		{ID: "top", Bounds: Rect{Width: 2, Height: 1}, Pixels: []byte{1, 2}},
		{ID: "bottom", Bounds: Rect{Y: 1, Width: 2, Height: 1}, Pixels: []byte{3, 4}},
	}
	for _, tile := range tiles {
		if err := catalog.Put(tile); err != nil {
			t.Fatal(err)
		}
	}
	return catalog
}

// TestAssembleDoesNotMutateRequest guards the audit-trail contract: the caller
// keeps the original Request to record the order in which the user selected
// tiles, so Assemble must not rewrite request.TileIDs. The chosen order is
// intentionally not sorted so an in-place sort is observable. Both the
// cache-miss (assembly) and cache-hit paths are exercised.
func TestAssembleDoesNotMutateRequest(t *testing.T) {
	service, err := NewService(twoRowTileCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	request := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"top", "bottom"}}
	wantIDs := append([]string(nil), request.TileIDs...)

	if _, err := service.Assemble(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(request.TileIDs, wantIDs) {
		t.Fatalf("request mutated after cache miss: got %v, want %v", request.TileIDs, wantIDs)
	}

	if _, err := service.Assemble(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(request.TileIDs, wantIDs) {
		t.Fatalf("request mutated after cache hit: got %v, want %v", request.TileIDs, wantIDs)
	}
}

// TestAssembleReusesCacheForEquivalentRequests verifies that requests carrying
// the same tiles in a different order still map to one cache entry (so the
// equivalent assembly result is reused), while neither request is mutated.
func TestAssembleReusesCacheForEquivalentRequests(t *testing.T) {
	counter := &countingCatalog{inner: twoRowTileCatalog(t)}
	service, err := NewService(counter)
	if err != nil {
		t.Fatal(err)
	}

	reqA := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"top", "bottom"}}
	reqB := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"bottom", "top"}}
	wantA := append([]string(nil), reqA.TileIDs...)
	wantB := append([]string(nil), reqB.TileIDs...)

	first, err := service.Assemble(context.Background(), reqA)
	if err != nil {
		t.Fatal(err)
	}
	missGets := counter.gets
	if missGets == 0 {
		t.Fatalf("expected catalog lookups during assembly, got %d", missGets)
	}

	second, err := service.Assemble(context.Background(), reqB)
	if err != nil {
		t.Fatal(err)
	}
	if counter.gets != missGets {
		t.Fatalf("equivalent request should hit the cache: catalog lookups grew from %d to %d", missGets, counter.gets)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("equivalent requests produced different results: %#v vs %#v", first, second)
	}
	if !reflect.DeepEqual(reqA.TileIDs, wantA) {
		t.Fatalf("request A mutated: got %v, want %v", reqA.TileIDs, wantA)
	}
	if !reflect.DeepEqual(reqB.TileIDs, wantB) {
		t.Fatalf("request B mutated: got %v, want %v", reqB.TileIDs, wantB)
	}
}

// TestCacheKeyPreservesRequestOrderAndIsOrderIndependent pins down the root
// cause directly: CacheKey must not sort the caller's slice, and equivalent
// requests (same canvas, same tile set, any order) must yield one key.
func TestCacheKeyPreservesRequestOrderAndIsOrderIndependent(t *testing.T) {
	req := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"top", "bottom"}}
	wantIDs := append([]string(nil), req.TileIDs...)

	key := CacheKey(req)

	if !reflect.DeepEqual(req.TileIDs, wantIDs) {
		t.Fatalf("CacheKey mutated request: got %v, want %v", req.TileIDs, wantIDs)
	}
	equivalent := Request{Canvas: req.Canvas, TileIDs: []string{"bottom", "top"}}
	if got := CacheKey(equivalent); got != key {
		t.Fatalf("equivalent requests produced different cache keys: %q vs %q", got, key)
	}
}

package tileasm

import (
	"reflect"
	"testing"
)

func TestCacheKeyPreservesRequestOrder(t *testing.T) {
	request := Request{
		Canvas:  Size{Width: 2, Height: 2},
		TileIDs: []string{"z-top", "a-bottom"},
	}
	wantTileIDs := append([]string(nil), request.TileIDs...)

	key := CacheKey(request)
	if !reflect.DeepEqual(request.TileIDs, wantTileIDs) {
		t.Fatalf("cache key mutated request tile order: got %v, want %v", request.TileIDs, wantTileIDs)
	}

	equivalent := Request{
		Canvas:  request.Canvas,
		TileIDs: []string{"a-bottom", "z-top"},
	}
	if equivalentKey := CacheKey(equivalent); equivalentKey != key {
		t.Fatalf("equivalent tile sets produced different cache keys: %q and %q", key, equivalentKey)
	}
}

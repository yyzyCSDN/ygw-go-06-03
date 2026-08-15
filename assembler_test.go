package tileasm

import (
	"context"
	"errors"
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

// TestServiceDoesNotCacheFailedAssembly guards against a regression where an
// incomplete (failed) assembly was written into the success cache. With only the
// upper half of a 2x2 canvas supplied, Plan reports ErrCanvasGap. The first
// request must surface that error, and a verbatim retry must surface it again
// instead of returning a cached, empty "successful" result.
func TestServiceDoesNotCacheFailedAssembly(t *testing.T) {
	catalog := NewMemoryCatalog()
	top := Tile{ID: "top", Bounds: Rect{Width: 2, Height: 1}, Pixels: []byte{1, 2}}
	if err := catalog.Put(top); err != nil {
		t.Fatal(err)
	}
	service, err := NewService(catalog)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"top"}}

	// First attempt: the bottom row of the canvas is uncovered, so the layout
	// has a gap and the assembly must fail.
	firstResult, firstErr := service.Assemble(context.Background(), request)
	if !errors.Is(firstErr, ErrCanvasGap) {
		t.Fatalf("first request: expected ErrCanvasGap, got %v", firstErr)
	}
	if firstResult.Image.Size != (Size{}) || firstResult.Image.Pixels != nil {
		t.Fatalf("first request: expected empty result on failure, got %+v", firstResult)
	}

	// Retry the identical request. The failed result must not have been cached,
	// so the assembler runs again and the same gap error is reported rather than
	// a cached empty success.
	retryResult, retryErr := service.Assemble(context.Background(), request)
	if !errors.Is(retryErr, ErrCanvasGap) {
		t.Fatalf("repeated request: expected ErrCanvasGap, got %v (result %+v)", retryErr, retryResult)
	}
	if retryResult.Image.Size != (Size{}) || retryResult.Image.Pixels != nil {
		t.Fatalf("repeated request: expected empty result on failure, got %+v", retryResult)
	}
}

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

func TestServiceDoesNotCacheFailedAssembly(t *testing.T) {
	catalog := NewMemoryCatalog()
	if err := catalog.Put(Tile{ID: "top", Bounds: Rect{Width: 2, Height: 1}, Pixels: []byte{1, 2}}); err != nil {
		t.Fatal(err)
	}
	service, err := NewService(catalog)
	if err != nil {
		t.Fatal(err)
	}
	request := Request{Canvas: Size{Width: 2, Height: 2}, TileIDs: []string{"top"}}
	for attempt := 1; attempt <= 2; attempt++ {
		if _, err := service.Assemble(context.Background(), request); !errors.Is(err, ErrCanvasGap) {
			t.Fatalf("attempt %d should report canvas gap, got %v", attempt, err)
		}
	}
}

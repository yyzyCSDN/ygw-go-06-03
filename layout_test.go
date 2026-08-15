package tileasm

import (
	"errors"
	"testing"
)

func TestPlanDetectsGapAndOverlap(t *testing.T) {
	canvas := Size{Width: 2, Height: 2}
	left := Tile{ID: "left", Bounds: Rect{Width: 1, Height: 2}, Pixels: []byte{1, 2}}
	right := Tile{ID: "right", Bounds: Rect{X: 1, Width: 1, Height: 2}, Pixels: []byte{3, 4}}
	if _, err := Plan(canvas, []Tile{left, right}); err != nil {
		t.Fatalf("valid layout rejected: %v", err)
	}
	if _, err := Plan(canvas, []Tile{left}); !errors.Is(err, ErrCanvasGap) {
		t.Fatalf("expected gap, got %v", err)
	}
	overlap := right.Clone()
	overlap.Bounds.X = 0
	if _, err := Plan(canvas, []Tile{left, overlap}); !errors.Is(err, ErrTileOverlap) {
		t.Fatalf("expected overlap, got %v", err)
	}
}

func TestPlanUsesCanvasWidthAsRowStride(t *testing.T) {
	top := Tile{ID: "top", Bounds: Rect{Width: 3, Height: 1}, Pixels: []byte{1, 2, 3}}
	bottom := Tile{ID: "bottom", Bounds: Rect{Y: 1, Width: 3, Height: 1}, Pixels: []byte{4, 5, 6}}
	layout, err := Plan(Size{Width: 3, Height: 2}, []Tile{bottom, top})
	if err != nil {
		t.Fatalf("valid rectangular layout rejected: %v", err)
	}
	if len(layout.Tiles) != 2 || layout.Tiles[0].ID != "top" || layout.Tiles[1].ID != "bottom" {
		t.Fatalf("unexpected tile order: %+v", layout.Tiles)
	}
}

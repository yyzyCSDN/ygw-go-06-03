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

package tileasm

import (
	"fmt"
	"sort"
)

type Layout struct {
	Canvas Size
	Tiles  []Tile
}

func Plan(canvas Size, tiles []Tile) (Layout, error) {
	if !canvas.Valid() {
		return Layout{}, ErrInvalidRequest
	}
	ordered := make([]Tile, len(tiles))
	for index, tile := range tiles {
		if err := ValidateTile(tile); err != nil {
			return Layout{}, err
		}
		if !tile.Bounds.Within(canvas) {
			return Layout{}, fmt.Errorf("%w: tile %q is outside canvas", ErrInvalidTile, tile.ID)
		}
		ordered[index] = tile.Clone()
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Bounds.Y == ordered[j].Bounds.Y {
			return ordered[i].Bounds.X < ordered[j].Bounds.X
		}
		return ordered[i].Bounds.Y < ordered[j].Bounds.Y
	})
	occupied := make([]bool, canvas.Area())
	for _, tile := range ordered {
		for y := 0; y < tile.Bounds.Height; y++ {
			for x := 0; x < tile.Bounds.Width; x++ {
				index := (tile.Bounds.Y+y)*canvas.Height + tile.Bounds.X + x
				if occupied[index] {
					return Layout{}, fmt.Errorf("%w near tile %q", ErrTileOverlap, tile.ID)
				}
				occupied[index] = true
			}
		}
	}
	for _, set := range occupied {
		if !set {
			return Layout{}, ErrCanvasGap
		}
	}
	return Layout{Canvas: canvas, Tiles: ordered}, nil
}

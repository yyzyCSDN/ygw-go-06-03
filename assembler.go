package tileasm

import (
	"context"
	"fmt"
)

type Assembler struct {
	catalog Catalog
}

func NewAssembler(catalog Catalog) (*Assembler, error) {
	if catalog == nil {
		return nil, fmt.Errorf("tile catalog is required")
	}
	return &Assembler{catalog: catalog}, nil
}

func (a *Assembler) Assemble(ctx context.Context, request Request) (Result, error) {
	if err := ValidateRequest(request); err != nil {
		return Result{}, err
	}
	tiles := make([]Tile, 0, len(request.TileIDs))
	for _, id := range request.TileIDs {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		tile, err := a.catalog.Get(ctx, id)
		if err != nil {
			return Result{}, fmt.Errorf("load tile %q: %w", id, err)
		}
		tiles = append(tiles, tile)
	}
	layout, err := Plan(request.Canvas, tiles)
	if err != nil {
		return Result{}, err
	}
	canvas, err := NewCanvas(layout.Canvas)
	if err != nil {
		return Result{}, err
	}
	for _, tile := range layout.Tiles {
		if err := canvas.Blit(tile); err != nil {
			return Result{}, err
		}
	}
	return NewResult(canvas.Image(), layout), nil
}

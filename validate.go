package tileasm

import (
	"fmt"
	"strings"
)

func ValidateTile(tile Tile) error {
	if strings.TrimSpace(tile.ID) == "" || !tile.Bounds.Valid() {
		return ErrInvalidTile
	}
	if len(tile.Pixels) != tile.Bounds.Area() {
		return fmt.Errorf("%w: tile %q has %d pixels for area %d", ErrInvalidTile, tile.ID, len(tile.Pixels), tile.Bounds.Area())
	}
	return nil
}

func ValidateRequest(request Request) error {
	if !request.Canvas.Valid() || len(request.TileIDs) == 0 {
		return ErrInvalidRequest
	}
	seen := make(map[string]struct{}, len(request.TileIDs))
	for _, id := range request.TileIDs {
		if strings.TrimSpace(id) == "" {
			return ErrInvalidRequest
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("%w: %s", ErrDuplicateTile, id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

package tileasm

import "fmt"

type Canvas struct {
	size   Size
	pixels []byte
}

func NewCanvas(size Size) (*Canvas, error) {
	if !size.Valid() {
		return nil, ErrInvalidRequest
	}
	return &Canvas{size: size, pixels: make([]byte, size.Area())}, nil
}

func (c *Canvas) Blit(tile Tile) error {
	if err := ValidateTile(tile); err != nil {
		return err
	}
	if !tile.Bounds.Within(c.size) {
		return fmt.Errorf("%w: tile %q is outside canvas", ErrInvalidTile, tile.ID)
	}
	for y := 0; y < tile.Bounds.Height; y++ {
		sourceStart := y * tile.Bounds.Width
		targetStart := (tile.Bounds.Y+y)*c.size.Width + tile.Bounds.X
		copy(c.pixels[targetStart:targetStart+tile.Bounds.Width], tile.Pixels[sourceStart:sourceStart+tile.Bounds.Width])
	}
	return nil
}

func (c *Canvas) Image() Image {
	return Image{Size: c.size, Pixels: append([]byte(nil), c.pixels...)}
}

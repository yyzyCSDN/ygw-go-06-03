package main

import (
	"context"
	"fmt"

	"example.com/ygw-go-06-03"
)

func main() {
	catalog := tileasm.NewMemoryCatalog()
	_ = catalog.Put(tileasm.Tile{ID: "left", Bounds: tileasm.Rect{Width: 1, Height: 2}, Pixels: []byte{10, 20}})
	_ = catalog.Put(tileasm.Tile{ID: "right", Bounds: tileasm.Rect{X: 1, Width: 1, Height: 2}, Pixels: []byte{30, 40}})
	service, err := tileasm.NewService(catalog)
	if err != nil {
		panic(err)
	}
	result, err := service.Assemble(context.Background(), tileasm.Request{Canvas: tileasm.Size{Width: 2, Height: 2}, TileIDs: []string{"left", "right"}})
	if err != nil {
		panic(err)
	}
	fmt.Printf("assembled %d pixels with checksum %.8s\n", len(result.Image.Pixels), result.Manifest.Checksum)
}

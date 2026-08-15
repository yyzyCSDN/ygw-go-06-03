package tileasm

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

type Manifest struct {
	Size     Size     `json:"size"`
	TileIDs  []string `json:"tile_ids"`
	Checksum string   `json:"checksum"`
}

type Result struct {
	Image    Image    `json:"image"`
	Manifest Manifest `json:"manifest"`
}

func NewResult(image Image, layout Layout) Result {
	ids := make([]string, len(layout.Tiles))
	for index, tile := range layout.Tiles {
		ids[index] = tile.ID
	}
	hash := sha256.Sum256([]byte(strings.Join(ids, "\x00")))
	return Result{
		Image:    image.Clone(),
		Manifest: Manifest{Size: image.Size, TileIDs: ids, Checksum: hex.EncodeToString(hash[:])},
	}
}

func (r Result) Clone() Result {
	r.Image = r.Image.Clone()
	r.Manifest.TileIDs = append([]string(nil), r.Manifest.TileIDs...)
	return r
}

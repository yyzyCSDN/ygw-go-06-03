package tileasm

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestManifestChecksumTracksImagePixels(t *testing.T) {
	layout := Layout{
		Canvas: Size{Width: 1, Height: 1},
		Tiles: []Tile{{
			ID:     "logo",
			Bounds: Rect{Width: 1, Height: 1},
		}},
	}

	first := NewResult(Image{Size: layout.Canvas, Pixels: []byte{0x11}}, layout)
	second := NewResult(Image{Size: layout.Canvas, Pixels: []byte{0x22}}, layout)
	if first.Manifest.Checksum == second.Manifest.Checksum {
		t.Fatalf("different image pixels produced the same checksum: %s", first.Manifest.Checksum)
	}

	want := sha256.Sum256([]byte{0x11})
	if got := first.Manifest.Checksum; got != hex.EncodeToString(want[:]) {
		t.Fatalf("checksum does not describe image pixels: got %s, want %s", got, hex.EncodeToString(want[:]))
	}
}

package tileasm

import (
	"strings"
	"testing"
)

func TestDecodeManifestRejectsUnknownFields(t *testing.T) {
	checksum := strings.Repeat("0", 64)
	valid := []byte(`{"size":{"width":1,"height":1},"tile_ids":["hero"],"checksum":"` + checksum + `"}`)
	if _, err := DecodeManifest(valid); err != nil {
		t.Fatalf("supported manifest was rejected: %v", err)
	}

	unknown := []byte(`{"size":{"width":1,"height":1},"tile_ids":["hero"],"checksum":"` + checksum + `","schema_version":2}`)
	if manifest, err := DecodeManifest(unknown); err == nil {
		t.Fatalf("manifest with unsupported field was accepted: %+v", manifest)
	}
}

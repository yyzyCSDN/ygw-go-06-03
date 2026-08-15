package tileasm

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func EncodeManifest(manifest Manifest) ([]byte, error) {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode tile manifest: %w", err)
	}
	return data, nil
}

func DecodeManifest(data []byte) (Manifest, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	// Reject any field the current manifest schema does not know about so
	// that an incompatible (e.g. schema_version-bearing) or misspelled
	// manifest can never slip through as a valid one.
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode tile manifest: %w", err)
	}
	if !manifest.Size.Valid() || len(manifest.TileIDs) == 0 || len(manifest.Checksum) != 64 {
		return Manifest{}, ErrInvalidRequest
	}
	return manifest, nil
}

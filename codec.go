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

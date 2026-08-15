package tileasm

import (
	"errors"
	"strings"
	"testing"
)

// validManifestJSON builds a minimal, well-formed manifest payload that only
// uses fields the current schema understands. Extra fields are appended by
// callers of this helper.
func validManifestJSON(t *testing.T, extra string) []byte {
	t.Helper()
	const base = `{
  "size": {"width": 2, "height": 2},
  "tile_ids": ["left", "right"],
  "checksum": "0000000000000000000000000000000000000000000000000000000000000000"`
	if extra == "" {
		return []byte(base + "\n}")
	}
	return []byte(base + ",\n  " + extra + "\n}")
}

func TestDecodeManifestAcceptsKnownFields(t *testing.T) {
	data := validManifestJSON(t, "")
	manifest, err := DecodeManifest(data)
	if err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	if manifest.Size != (Size{Width: 2, Height: 2}) {
		t.Fatalf("unexpected size: %+v", manifest.Size)
	}
	if len(manifest.TileIDs) != 2 || manifest.TileIDs[0] != "left" || manifest.TileIDs[1] != "right" {
		t.Fatalf("unexpected tile ids: %v", manifest.TileIDs)
	}
	if len(manifest.Checksum) != 64 {
		t.Fatalf("unexpected checksum: %q", manifest.Checksum)
	}
}

func TestDecodeManifestRejectsUnknownSchemaVersion(t *testing.T) {
	data := validManifestJSON(t, `"schema_version": 2`)
	if _, err := DecodeManifest(data); err == nil {
		t.Fatal("manifest with unsupported schema_version field was accepted")
	}
}

func TestDecodeManifestRejectsAnyUnknownField(t *testing.T) {
	cases := map[string]string{
		"schema_version": `"schema_version": 2`,
		"author":         `"author": "nobody"`,
		"misspelled_tile": `"tiley_ids": ["left"]`,
		"misspelled_checksum": `"checksm": "deadbeef"`,
		"nested_unknown": `"metadata": {"created_at": "now"}`,
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			data := validManifestJSON(t, extra)
			_, err := DecodeManifest(data)
			if err == nil {
				t.Fatalf("manifest with unknown %q field was accepted", name)
			}
			// The rejection must come from decoding, not from the loose
			// field-validation fallback, so that callers see an explicit
			// format-incompatibility error rather than a silent drop.
			if !strings.Contains(err.Error(), "decode tile manifest") {
				t.Fatalf("expected decode error for unknown %q field, got: %v", name, err)
			}
		})
	}
}

func TestEncodeThenDecodeManifestRoundTrips(t *testing.T) {
	original := Manifest{
		Size:     Size{Width: 2, Height: 2},
		TileIDs:  []string{"left", "right"},
		Checksum: "0000000000000000000000000000000000000000000000000000000000000000",
	}
	data, err := EncodeManifest(original)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	decoded, err := DecodeManifest(data)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if decoded.Size != original.Size || len(decoded.TileIDs) != 2 || decoded.Checksum != original.Checksum {
		t.Fatalf("round-trip mismatch: got %+v", decoded)
	}
}

func TestDecodeManifestStillRejectsInvalidValues(t *testing.T) {
	cases := map[string]string{
		"bad size":     `{"size": {"width": 0, "height": 2}, "tile_ids": ["a"], "checksum": "0000000000000000000000000000000000000000000000000000000000000000"}`,
		"no tiles":     `{"size": {"width": 2, "height": 2}, "tile_ids": [], "checksum": "0000000000000000000000000000000000000000000000000000000000000000"}`,
		"short checksum": `{"size": {"width": 2, "height": 2}, "tile_ids": ["a"], "checksum": "short"}`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := DecodeManifest([]byte(payload))
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest for %q, got: %v", name, err)
			}
		})
	}
}

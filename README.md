# Image Tile Assembler

Image Tile Assembler rebuilds a grayscale canvas from rectangular tiles. It validates geometry and pixel payloads, detects overlaps and gaps, loads tiles through a catalog, caches completed images, and emits a checksum-backed manifest.

Run `go run ./cmd/tile-demo` for an example. The full local verification commands are `go test ./...`, `go build ./...`, and `go vet ./...`.

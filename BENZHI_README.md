# Docker verification

The image keeps the complete Go toolchain for the grayscale tile assembler, including layout validation, catalog loading, canvas assembly, caching, and checksum manifests.

```bash
./build_benzhi_docker.sh ygw-go-06-03:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-06-03:arm64 linux/arm64
docker run --rm -it ygw-go-06-03:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/tile-demo
```

.PHONY: build test check dist

build:
	go build -o modus ./cmd/modus

test:
	go vet ./...
	go test ./...

# Everything a release contains: binaries, install scripts, licence and checksums.
dist:
	mkdir -p dist
	for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64; do \
		os=$${target%/*}; arch=$${target#*/}; ext=; \
		if [ $$os = windows ]; then ext=.exe; fi; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags="-s -w" \
			-o dist/modus_$${os}_$$arch$$ext ./cmd/modus || exit 1; \
	done
	cp install.sh install.ps1 LICENSE dist/
	cd dist && if command -v sha256sum >/dev/null; then sha256sum modus_* install.* LICENSE; else shasum -a 256 modus_* install.* LICENSE; fi > SHA256SUMS

# Run Modus on this repository's own documents.
check: build
	./modus validate
	./modus stale

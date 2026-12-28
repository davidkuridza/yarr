VERSION=$(shell git describe --exact-match --tags HEAD 2>/dev/null || echo bleeding)
GITHASH=$(shell git rev-parse --short=8 HEAD)

GO_TAGS    = sqlite_foreign_keys sqlite_json sqlite_fts5
GO_LDFLAGS = -s -w -X 'main.Version=$(VERSION)' -X 'main.GitHash=$(GITHASH)'

GO_FLAGS         = -tags "$(GO_TAGS)"     -ldflags="$(GO_LDFLAGS)"
GO_FLAGS_DEBUG   = -tags "$(GO_TAGS) debug"

export CGO_ENABLED=1

default: test host

# build targets

assets:
	go generate ./src/assets

host: assets
	go build $(GO_FLAGS) -o out/yarr ./cmd/yarr

darwin_amd64: assets
	GOOS=darwin GOARCH=amd64 go build $(GO_FLAGS) -o out/$@/yarr ./cmd/yarr

darwin_arm64: assets
	GOOS=darwin GOARCH=arm64 go build $(GO_FLAGS) -o out/$@/yarr ./cmd/yarr

linux_amd64: assets
	CC="zig cc -target x86_64-linux-musl -O2 -g0" CGO_CFLAGS="-D_LARGEFILE64_SOURCE" GOOS=linux GOARCH=amd64 \
	go build $(GO_FLAGS) -o out/$@/yarr ./cmd/yarr

linux_arm64: assets
	CC="zig cc -target aarch64-linux-musl -O2 -g0" CGO_CFLAGS="-D_LARGEFILE64_SOURCE" GOOS=linux GOARCH=arm64 \
	go build $(GO_FLAGS) -o out/$@/yarr ./cmd/yarr

linux_armv7: assets
	CC="zig cc -target arm-linux-musleabihf -O2 -g0" CGO_CFLAGS="-D_LARGEFILE64_SOURCE" GOOS=linux GOARCH=arm GOARM=7 \
	go build $(GO_FLAGS) -o out/$@/yarr ./cmd/yarr

windows_amd64: assets
	CC="zig cc -target x86_64-windows-gnu" GOOS=windows GOARCH=amd64 go build $(GO_FLAGS) -o out/$@/yarr.exe ./cmd/yarr

windows_arm64: assets
	CC="zig cc -target aarch64-windows-gnu" GOOS=windows GOARCH=arm64 go build $(GO_FLAGS) -o out/$@/yarr.exe ./cmd/yarr

YARR_DB ?= local.db

serve:
	go run $(GO_FLAGS_DEBUG) ./cmd/yarr -db "$(YARR_DB)" -addr 127.0.0.1:7071

check:
	npx --yes -p typescript@7.1.2 tsc --noEmit
	go vet -tags "$(GO_TAGS)" ./...

test: assets check
	go test $(GO_FLAGS) ./...

.PHONY: \
	assets \
	host \
	darwin_amd64 \
	darwin_arm64 \
	windows_amd64 \
	windows_arm64 \
	serve serve_postgres test check

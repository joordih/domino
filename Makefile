BINARY := domino
PKG    := ./cmd/domino
BUILD  := build

export CGO_ENABLED := 0

.PHONY: all build release test clean \
	linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64

all: build

build:
	go build -o $(BUILD)/$(BINARY) $(PKG)

release: linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64

linux-amd64: export GOOS := linux
linux-amd64: export GOARCH := amd64
linux-amd64:
	go build -o $(BUILD)/$(BINARY)-linux-amd64 $(PKG)

linux-arm64: export GOOS := linux
linux-arm64: export GOARCH := arm64
linux-arm64:
	go build -o $(BUILD)/$(BINARY)-linux-arm64 $(PKG)

darwin-amd64: export GOOS := darwin
darwin-amd64: export GOARCH := amd64
darwin-amd64:
	go build -o $(BUILD)/$(BINARY)-darwin-amd64 $(PKG)

darwin-arm64: export GOOS := darwin
darwin-arm64: export GOARCH := arm64
darwin-arm64:
	go build -o $(BUILD)/$(BINARY)-darwin-arm64 $(PKG)

windows-amd64: export GOOS := windows
windows-amd64: export GOARCH := amd64
windows-amd64:
	go build -o $(BUILD)/$(BINARY)-windows-amd64.exe $(PKG)

test:
	go test ./...

clean:
	rm -rf $(BUILD)

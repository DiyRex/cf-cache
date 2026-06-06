BINARY := cf-cache
PKG     := github.com/diyrex/cf-cache/internal/cli
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION)

.PHONY: build install test fmt vet clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) .

install: build
	install -m 0755 bin/$(BINARY) $${GOBIN:-$$HOME/go/bin}/$(BINARY)

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -rf bin

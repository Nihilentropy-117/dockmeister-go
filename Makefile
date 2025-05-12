VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build run test clean

build:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o dockmeister .

run: build
	./dockmeister

test:
	go test ./...

vet:
	go vet ./...

build-linux-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o dist/dockmeister-linux-amd64 .

build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o dist/dockmeister-linux-arm64 .

clean:
	rm -f dockmeister
	rm -rf dist/

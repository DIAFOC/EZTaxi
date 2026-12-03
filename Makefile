SHELL := /bin/bash
VERSION ?= 1.1.0
GO ?= go

.PHONY: all build test image appimage clean run healthcheck oci-run gui gui-build gui-run gui-appimage gui-test

all: build

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/taxi-central ./cmd/taxi-central
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o bin/taxi-setup ./cmd/taxi-setup
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o bin/taxi-privprobe ./cmd/taxi-privprobe

test:
	$(GO) test -tags ci ./...

gui-test:
	$(GO) test -tags ci ./internal/gui

gui:
	CGO_ENABLED=1 $(GO) build -trimpath -ldflags="-s -w -X main.version=1.1.0" -o bin/taxi-central-gui ./cmd/taxi-central-gui

gui-build:
	./scripts/build-gui.sh

gui-run:
	./scripts/run-gui.sh

gui-appimage:
	./scripts/build-gui-appimage.sh

image:
	./scripts/build-oci.sh

oci-run:
	./scripts/run-oci.sh

appimage:
	./scripts/build-appimage.sh

healthcheck:
	./bin/taxi-central --healthcheck

run:
	./bin/taxi-central

clean:
	rm -rf bin dist build

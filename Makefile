BINARY ?= pon_monitor
GO ?= go

.PHONY: all web build test clean

all: build

web:
	cd web && npm ci
	cd web && npm run build

build: web
	CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=5 $(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) .

test:
	$(GO) test ./...

clean:
	rm -rf $(BINARY) web/dist/assets web/dist/index.html web/dist/favicon.ico

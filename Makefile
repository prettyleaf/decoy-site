BIN      ?= decoy-site
VERSION  ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
LDFLAGS  := -s -w

# Sample values for local preview only.
PREVIEW_ENV := SITE_BRAND="Northwind Ingest" SITE_HOST=edge-1.example.com SITE_REGION=eu-north-1 \
               SITE_CITY=Stockholm SITE_EMAIL=hello@example.com SITE_COMPANY="Northwind Labs AB, Stockholm"

.PHONY: build run test dist clean

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN) .

run: build
	$(PREVIEW_ENV) ./$(BIN) -root web -listen 127.0.0.1:8088 -access-log

test:
	go vet ./...
	go test ./...

dist:
	mkdir -p dist
	for arch in amd64 arm64; do \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' -o dist/$(BIN) . && \
		tar -czf dist/$(BIN)-$(VERSION)-linux-$$arch.tar.gz -C dist $(BIN) -C .. web deploy README.md LICENSE && \
		rm dist/$(BIN); \
	done

clean:
	rm -rf $(BIN) dist

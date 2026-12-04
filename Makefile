APPS   := artp artpd
ARCHES := amd64 arm64
DIST   := dist
PREFIX ?= /usr/local

BINARIES := $(foreach a,$(APPS),$(foreach c,$(ARCHES),$(DIST)/$(a)-linux-$(c)))

.PHONY: all
all: lint test build

.PHONY: build
build: $(BINARIES)

GOFILES := $(shell find cmd internal -name '*.go') go.mod go.sum

# dist/<app>-linux-<arch>, rebuilt whenever a source file changes
$(DIST)/%: $(GOFILES)
	@mkdir -p $(DIST)
	@app=$(word 1,$(subst -, ,$*)); arch=$(word 3,$(subst -, ,$*)); \
	CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags "-s -w" -o $@ ./cmd/$$app

.PHONY: lint
lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: files need formatting"; exit 1; }
	@go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...

.PHONY: test
test:
	@go vet ./...
	@go test ./...

.PHONY: install
install:
	@for app in $(APPS); do \
		CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(DESTDIR)$(PREFIX)/bin/$$app ./cmd/$$app || exit 1; \
	done

.PHONY: licenses
licenses:
	@scripts/third-party-licenses.sh > THIRD_PARTY_LICENSES

.PHONY: clean
clean:
	@rm -rf $(DIST)

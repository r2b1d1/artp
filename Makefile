BINARY := grs
ARCHES := amd64 arm64
BINARIES := $(ARCHES:%=$(BINARY)-linux-%)

.PHONY: all
all: test build

.PHONY: build
build: $(BINARIES)

$(BINARY)-linux-%:
	@GOOS=linux GOARCH=$* go build -o $@ .

.PHONY: test
test:
	@go test ./...

.PHONY: install
install: $(BINARY)-linux-$(shell go env GOARCH)
	@cp ./$(BINARY)-linux-$(shell go env GOARCH) /usr/bin/$(BINARY)

.PHONY: clean
clean:
	@rm -f $(BINARIES)

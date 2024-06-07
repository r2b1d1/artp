all: amd64

.PHONY: amd64
amd64:
	@GOOS=linux GOARCH=amd64 go build -x -o grs main.go

.PHONY: install
install:
	@cp ./grs /usr/bin/grs
.PHONY: clean
clean:
	@rm -rf grs

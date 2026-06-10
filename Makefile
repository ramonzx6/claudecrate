BINARY := claudecrate
PREFIX ?= $(HOME)/.local

.PHONY: build install clean test vet

build:
	go build -o $(BINARY) .

install:
	go install ./...

clean:
	rm -f $(BINARY)
	go clean ./...

test:
	go test ./...

vet:
	go vet ./...

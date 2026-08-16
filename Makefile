.PHONY: build test vet lint clean

BINARY=stockpile
DIR=$(shell go env GOMODCACHE)

build:
	go build -o $(BINARY) ./cmd/stockpile

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

clean:
	rm -f $(BINARY)

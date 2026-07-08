.PHONY: all build run test clean

BIN_DIR ?= ../bin
BIN_NAME ?= mail

all: build

build:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 go build -ldflags "-w -s" -o $(BIN_DIR)/$(BIN_NAME) ./cmd/mail

run:
	go run ./cmd/mail -config ./config/dev/mail@dev.yaml

test:
	go test ./...

clean:
	rm -f $(BIN_DIR)/$(BIN_NAME)

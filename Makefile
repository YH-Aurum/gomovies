APP_NAME := gomovies
BUILD_DIR := bin
DOCKER_IMAGE := $(APP_NAME):latest
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")

.PHONY: all tidy build test run docker clean help

## all: Kör tester och bygger
all: test build

## tidy: Hämtar beroenden och skapar go.sum
tidy:
	go mod tidy

## build: Kompilerar till bin/gomovies
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) .

## test: Kör alla tester
test:
	go test ./...

## run: Startar appen lokalt
run:
	go run .

## docker: Bygger Docker-image
docker:
	docker build -t $(DOCKER_IMAGE) -t $(APP_NAME):$(GIT_COMMIT) .

## clean: Tar bort byggfiler och lokal databas
clean:
	rm -rf $(BUILD_DIR) *.db
	go clean -testcache

## help: Visar kommandon
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //' | column -t -s ':'

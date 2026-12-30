
APP_NAME := drainer
DOCKER_IMAGE := $(APP_NAME):latest
MAIN_PATH := ./cmd/drainer

.PHONY: all build run test clean docker-build docker-run tidy deps

# Default target
all: build

# Build Go binary
build:
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/$(APP_NAME) $(MAIN_PATH)

# Run application locally
run:
	go run $(MAIN_PATH)

# Run tests
test:
	go test -v ./...

# Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE) .

# Run Docker container
docker-run:
	docker run --rm $(DOCKER_IMAGE)

# Download dependencies
deps:
	go mod download

# Tidy dependencies
tidy:
	go mod tidy

# Clean generated binaries
clean:
	rm -rf bin/

# Format Go code
fmt:
	go fmt ./...

# Run static analysis
vet:
	go vet ./...

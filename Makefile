
APP_NAME := drainer
VERSION := v1.0.0
DOCKER_IMAGE := $(APP_NAME):$(VERSION)
MAIN_PATH := ./cmd/drainer
REPO_NAME:= emzm17/${APP_NAME}:$(VERSION)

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

# Push Docker image to your repo
docker-push:
	docker tag $(DOCKER_IMAGE) $(REPO_NAME) && \
	docker push $(REPO_NAME)


# Stage 1: Build stage
FROM golang:1.24.1-alpine3.21 AS build

WORKDIR /app

# Download dependencies first (Docker layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy complete source code
COPY . .

# Build Go application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o drainer ./cmd/drainer

# Stage 2: Runtime stage
FROM alpine:3.21

WORKDIR /app

# Copy compiled binary
COPY --from=build /app/drainer .

# Run application
ENTRYPOINT ["/app/drainer"]

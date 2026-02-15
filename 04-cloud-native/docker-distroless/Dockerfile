# Multi-stage Dockerfile for Go (distroless)
# Produces tiny ~10MB image

# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with flags for small binary
# -s: strip symbols
# -w: no debug info
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/server

# Runtime stage (distroless)
FROM gcr.io/distroless/static:nonroot

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Run as non-root user
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/server"]

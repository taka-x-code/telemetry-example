# Stage 1: Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install build tools
RUN apk add --no-cache git

# Copy go.mod and go.sum first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Distroless runtime
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Expose API port
EXPOSE 8081

# Run the binary
ENTRYPOINT ["/app/server"]

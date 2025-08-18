# Build stage
FROM golang:1.25.0-alpine AS builder

WORKDIR /app

# Install git for dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o besu-config-generator .

# Final stage
FROM alpine:3.22

# Install ca-certificates for HTTPS requests and wget for health checks 
RUN apk --no-cache add ca-certificates wget

WORKDIR /app

# Create directories for standalone mode
RUN mkdir -p /app/output /app/logs

# Copy the binary from builder stage
COPY --from=builder /app/besu-config-generator .

# Create non-root user for security
RUN addgroup -g 1000 besu && \
    adduser -D -s /bin/sh -u 1000 -G besu besu && \
    chown -R besu:besu /app

USER besu

# Expose port
EXPOSE 8080

# Environment variables
ENV RUN_MODE=kubernetes
ENV OUTPUT_DIR=/app/output
ENV GIN_MODE=release

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the binary
CMD ["./besu-config-generator"] 
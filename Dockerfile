# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies for CGO (SQLite)
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

# Download dependencies first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application with CGO enabled for SQLite
RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags '-linkmode external -extldflags "-static"' -o envision .

# Runtime stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata wget

# Create non-root user for security
RUN addgroup -S envision && adduser -S envision -G envision

WORKDIR /app

# Copy binary and templates from builder
COPY --from=builder /app/envision .
COPY --from=builder /app/templates ./templates

# Create data directory for SQLite database
RUN mkdir -p /app/data && chown -R envision:envision /app

# Switch to non-root user
USER envision

# Expose default port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Set default environment variables
ENV PORT=8080

ENTRYPOINT ["./envision"]

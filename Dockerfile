# Build stage
FROM golang:1.25.1-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git gcc musl-dev sqlite-dev

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

COPY .env .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o server .

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates sqlite wget

# Create app directory
WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/server .

COPY --from=builder /app/.env .

# Copy static files and templates
COPY --from=builder /app/web ./web

# Copy SSL configuration (if exists)
COPY --from=builder /app/ssl ./ssl

# Create directories for uploads and database
RUN mkdir -p /app/web/static/uploads /app/data

# Set permissions
RUN chmod +x /app/server

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=40s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Run the application
CMD ["./server"]


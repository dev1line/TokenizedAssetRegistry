FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make curl

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bridge-service .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/bridge-service .

# Copy proto files
COPY --from=builder /app/proto ./proto

# Expose ports
EXPOSE 50051 8080

# Add healthcheck
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s \
  CMD curl -f http://localhost:8080/health || exit 1

# Run the bridge service
CMD ["./bridge-service"]

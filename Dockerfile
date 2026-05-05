# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Use Go proxy to get stable module downloads
ENV GOPROXY=https://proxy.golang.org,direct

# Copy only go.mod to allow the builder to generate go.sum reliably
COPY go.mod ./

# Download modules (will generate go.sum inside the build container)
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o telegram-bot .

# Runtime stage
FROM alpine:latest

# Install certificates and timezone data
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy compiled binary
COPY --from=builder /app/telegram-bot .

# Healthcheck for container
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD ["test", "-f", "/app/telegram-bot"] || exit 1

# Run the bot
CMD ["./telegram-bot"]

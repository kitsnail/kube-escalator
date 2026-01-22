# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o kube-escalator ./cmd/server

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/kube-escalator .

# Create non-root user
RUN addgroup -g 1000 escalator && \
    adduser -D -u 1000 -G escalator escalator && \
    chown -R escalator:escalator /app

USER escalator

EXPOSE 8080

ENTRYPOINT ["/app/kube-escalator"]
CMD ["--config", "/etc/kube-escalator/config.yaml"]

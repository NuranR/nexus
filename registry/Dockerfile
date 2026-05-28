# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the binary statically
RUN CGO_ENABLED=0 GOOS=linux go build -o /nexus-registry ./cmd/server/main.go

# Run stage
FROM alpine:latest

WORKDIR /app

# Copy the compiled binary from the builder
COPY --from=builder /nexus-registry /app/nexus-registry

EXPOSE 8080

CMD ["/app/nexus-registry"]
# Multi-stage Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /api cmd/api/main.go
RUN go build -o /worker cmd/worker/main.go

# API Image
FROM alpine:latest AS api
WORKDIR /
COPY --from=builder /api /api
EXPOSE 8080
CMD ["/api"]

# Worker Image
FROM alpine:latest AS worker
WORKDIR /
COPY --from=builder /worker /worker
CMD ["/worker"]

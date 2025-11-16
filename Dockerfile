# ============================
# 1. Builder Stage
# ============================
FROM golang:1.19-alpine AS builder
# Gunakan Go module
ENV GO111MODULE=on
# Gunakan proxy (lebih cepat daripada direct)
ENV GOPROXY=https://proxy.golang.org,direct
# Go Sum DB ON (default lebih aman)
ENV GOSUMDB=sum.golang.org
# Disable CGO
ENV CGO_ENABLED=0
# Install git (wajib untuk ambil dependency)
RUN apk add --no-cache git

WORKDIR /app

# Copy go.mod dan go.sum terlebih dahulu (agar caching Docker bekerja)
COPY go.mod go.sum ./
# Download dependency
RUN go mod download
# Copy seluruh source code
COPY . .
# Build binary
RUN go build -o tj-vehicle-service ./cmd/api

# ============================
# 2. Runner Stage
# ============================
FROM alpine:3.17
WORKDIR /app
RUN apk add --no-cache ca-certificates
# Copy binary dari builder stage
COPY --from=builder /app/tj-vehicle-service .

COPY .env .env

EXPOSE 7000

CMD ["./tj-vehicle-service"]
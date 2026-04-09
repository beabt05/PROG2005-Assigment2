# Stage 1: Build
# Use the official Go image pinned to the same minor version as go.mod (1.22).
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

#Cache dependency downloads seperately from source change
COPY go.mod go.sum ./
RUN go mod download

# Buikld a statically-linked binary
COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -ldflags="-s -w" -o /envdash \
    ./cmd/server

# Stage 2: Runtime
#Minimal image, no shell and no package manager
FROM gcr.io/distroless/static-debian12

# HTTP calls to upstream APIs require certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary.
COPY --from=builder /envdash /envdash

# Default port 8080
EXPOSE 8080

# Run as a non-root user for security.
USER 65532:65532

ENTRYPOINT ["/envdash"]
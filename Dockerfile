# ---- Stage 1: Build --------------------------------------------------------
# Use the official Go image pinned to the same minor version as go.mod (1.22).
# The alpine variant keeps the build layer small.
FROM golang:1.22-alpine AS builder

# Install git so `go mod download` can fetch from private VCS if needed.
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy dependency manifests first so Docker caches the module download layer
# separately from the source code.  A change in application code will not
# invalidate this layer.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source tree and build a statically-linked binary.
COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /envdash \
    ./cmd/server

# ---- Stage 2: Runtime ------------------------------------------------------
# gcr.io/distroless/static-debian12 contains no shell, no package manager,
# and no unnecessary libraries.  The attack surface is minimal.
FROM gcr.io/distroless/static-debian12

# Copy CA certificates from the builder so HTTPS calls to upstream APIs work.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the compiled binary.
COPY --from=builder /envdash /envdash

# The application listens on PORT (default 8080).  Expose it so docker run -P
# and docker-compose port mapping work automatically.
EXPOSE 8080

# Run as a non-root user for security.
# distroless provides uid 65532 (nonroot).
USER 65532:65532

ENTRYPOINT ["/envdash"]
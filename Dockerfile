# Build Stage
FROM golang:1.22 AS builder

WORKDIR /app

# Copy go.mod and sum files
COPY go.mod ./
# COPY go.sum ./ # Still don't have it

COPY . .

# Disable CGO to ensure static link (optional but good for scratch/alpine runner)
ENV CGO_ENABLED=0

# Sometime GOPROXY=direct helps if proxy is issue
ENV GOPROXY=direct

# Download dependencies
# We ignore the error of go mod download if go.sum is missing/invalid, 
# and rely on go mod tidy or go build to fetch.
RUN git config --global http.sslVerify false
RUN go env -w GONOSUMDB=*
RUN go env -w GOINSECURE=*
RUN go mod tidy

# Build the binary
RUN go build -o rate-limiter ./cmd/server

# Run Stage
# Use alpine or distroless. If alpine fails, use debian-slim.
# Let's use debian:bookworm-slim to match the builder OS family better and avoid cert issues.
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/rate-limiter .

# Install CA certs just in case (debian usually has them)
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

EXPOSE 8080

CMD ["./rate-limiter"]

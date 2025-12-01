# Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go.mod and sum files
COPY go.mod ./
# COPY go.sum ./ # We don't have go.sum yet because we couldn't run go mod tidy, but usually present.
# Since we manually created go.mod, we might not have go.sum. 
# "Human" workaround: ignore go.sum if not present, or create empty. 
# But `go mod download` will fail without go.sum if validtion is strict? 
# Actually `go mod download` generates go.sum if missing usually? 
# Let's try to copy everything.

COPY . .

# Build the binary
RUN go build -o rate-limiter ./cmd/server

# Run Stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/rate-limiter .
# Copy scripts if any? No.

EXPOSE 8080

CMD ["./rate-limiter"]

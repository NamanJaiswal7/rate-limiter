# Rate Limiter Service

A distributed rate limiting service built with Go and Redis, using the Sliding Window algorithm.

## Features
- **Accurate Rate Limiting**: Sliding window algorithm ensures precision.
- **Distributed**: Backed by Redis, stateless application servers.
- **Observability**: Prometheus metrics for allowed/blocked requests and latencies.
- **Configurable**: Environment variable based configuration.

## Tech Stack
- **Go 1.22**
- **Redis** (7.x)
- **Prometheus**
- **Docker & Docker Compose**

## Getting Started

### Prerequisites
- Docker & Docker Compose

### Running the Service
```bash
docker-compose up --build
```

The service will be available at `http://localhost:8080`.
Prometheus metrics available at `http://localhost:9090`.

### Testing
Check the health:
```bash
curl http://localhost:8080/api/ping
```

Test Rate Limit (Default 5 req/min in docker-compose):
```bash
for i in {1..7}; do curl -v http://localhost:8080/api/user; done
```

## Configuration
| Env Variable | Default | Description |
|--------------|---------|-------------|
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `SERVER_PORT` | `8080` | Server port |
| `RATE_LIMIT` | `100` | Allowed requests per window |
| `WINDOW_DURATION` | `60` | Window duration in seconds |

## License
MIT

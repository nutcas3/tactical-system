# Tactical Engine (Go Service)

> **Real-time Opta F24 event processing and tactical alert generation**  
> Sub-100ms latency from pitch to iPad

[![Go Version](https://img.shields.io/badge/go-1.25.6-blue.svg)](https://golang.org)
[![WebSocket](https://img.shields.io/badge/websocket-gorilla-green.svg)](https://github.com/gorilla/websocket)
[![NATS](https://img.shields.io/badge/nats-1.48.0-purple.svg)](https://nats.io)

---

## What This Service Does

The **Tactical Engine** is the real-time heart of the platform. It:

1. **Ingests** Opta F24 event feeds at 25Hz
2. **Analyzes** events against your tactical style profile
3. **Generates** alerts when players drift from instructions
4. **Broadcasts** alerts via WebSocket to dashboards
5. **Publishes** to NATS for persistence and analytics

**Performance:** <50ms event-to-alert latency, handles 1,000+ events/second

---

## Quick Start

### Prerequisites

- Go 1.25.6+
- NATS server (optional, degrades gracefully)
- Docker (optional)

### Installation

```bash
# Clone repository
cd services/tactical-engine

# Install dependencies
go mod download

# Run locally
go run cmd/main.go
```

### Using Docker

```bash
# Build image
docker build -t tactical-engine .

# Run container
docker run -p 8080:8080 \
  -e DEFAULT_STYLE=gegenpressing \
  -e NATS_URL=nats://nats:4222 \
  tactical-engine
```

---

## Architecture

```
┌─────────────────┐
│  Opta F24 Feed  │
└────────┬────────┘
         │ XML/JSON Events
         ▼
┌─────────────────────────┐
│   HTTP Ingestor         │
│   /api/v1/events        │
│   /api/v1/feed/f24      │
└────────┬────────────────┘
         │ Parsed Events
         ▼
┌─────────────────────────┐
│  Tactical Processor     │
│  - Rolling window       │
│  - Style comparison     │
│  - Alert generation     │
└────────┬────────────────┘
         │ Alerts
         ├──────────────┬──────────────┐
         ▼              ▼              ▼
┌──────────────┐ ┌──────────┐ ┌──────────────┐
│  WebSocket   │ │   NATS   │ │  Analytics   │
│  Broadcast   │ │ Publisher│ │   Service    │
└──────────────┘ └──────────┘ └──────────────┘
```

---

## Project Structure

```
tactical-engine/
├── cmd/
│   └── main.go                    # Application entry point
├── pkg/
│   ├── alerts/
│   │   ├── types.go              # Alert and style definitions
│   │   ├── processor.go          # Tactical analysis engine
│   │   └── opta.go               # Opta event parsing
│   ├── config/
│   │   └── config.go             # Configuration loader
│   ├── ingestor/
│   │   └── ingestor.go           # HTTP event ingestion
│   ├── natsbridge/
│   │   └── publisher.go          # NATS message publishing
│   └── websocketserver/
│       └── server.go             # WebSocket server
├── go.mod
├── go.sum
├── Dockerfile
└── README.md
```

---

## API Endpoints

### Health Check

```bash
GET /health
```

**Response:**
```json
{
  "status": "ok",
  "style": "Gegenpressing",
  "uptime": "2h15m30s"
}
```

### Ingest Single Event

```bash
POST /api/v1/events
Content-Type: application/json

{
  "event_id": "12345",
  "type": "pass",
  "timestamp": "2024-02-15T14:23:45Z",
  "player_id": "p123",
  "x": 45.5,
  "y": 32.0,
  "end_x": 52.0,
  "end_y": 28.5,
  "outcome": "successful"
}
```

### Ingest Opta F24 XML Feed

```bash
POST /api/v1/feed/f24
Content-Type: application/xml

<F24 version="1.0">
  <Game id="12345">
    <Event id="1" type_id="1" .../>
    <Event id="2" type_id="3" .../>
  </Game>
</F24>
```

### Processor Statistics

```bash
GET /api/v1/stats
```

**Response:**
```json
{
  "events_processed": 1247,
  "alerts_generated": 23,
  "window_events": 156,
  "directness_ratio": 0.623
}
```

### WebSocket Connection

```bash
WS /match/{match_id}
```

**Client receives:**
```json
{
  "match_id": "12345",
  "alert": {
    "id": "alert_001",
    "severity": "medium",
    "alert_type": "low_pressing",
    "message": "Pressing height dropped to 52m (target: 65m)",
    "timestamp": "2024-02-15T14:23:45Z",
    "metric_value": 52.0,
    "threshold": 65.0,
    "player_ids": [7, 11, 9]
  }
}
```

---

## Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `LOG_LEVEL` | `info` | Logging level (debug, info, warn) |
| `DEFAULT_STYLE` | `gegenpressing` | Tactical style preset |
| `STYLE_CONFIG` | `""` | Path to custom style JSON |
| `WINDOW_SIZE` | `30` | Rolling window size (seconds) |
| `NATS_URL` | `nats://localhost:4222` | NATS server URL |
| `MATCH_ID` | `""` | Current match identifier |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `tactical_intelligence` | Database name |
| `DB_USER` | `coach` | Database user |
| `DB_PASSWORD` | `""` | Database password |
| `REDIS_URL` | `localhost:6379` | Redis URL |

### Tactical Style Configuration

Create a custom style JSON file:

```json
{
  "name": "Custom Tiki-Taka",
  "verticality_threshold": 8.0,
  "pressing_height": 58.0,
  "width_preference": 70.0,
  "directness_index": 0.45
}
```

Then set:
```bash
export STYLE_CONFIG=/path/to/style.json
```

### Built-in Styles

**Gegenpressing** (Default)
```go
{
  "name": "Gegenpressing",
  "verticality_threshold": 15.0,
  "pressing_height": 65.0,
  "width_preference": 68.0,
  "directness_index": 0.65
}
```

**Positional Play**
```go
{
  "name": "Positional Play",
  "verticality_threshold": 8.0,
  "pressing_height": 58.0,
  "width_preference": 70.0,
  "directness_index": 0.45
}
```

**Counter Attack**
```go
{
  "name": "Counter Attack",
  "verticality_threshold": 20.0,
  "pressing_height": 40.0,
  "width_preference": 55.0,
  "directness_index": 0.75
}
```

---

## Development

### Run with Hot Reload

```bash
# Install air for hot reload
go install github.com/cosmtrek/air@latest

# Run with auto-restart
air
```

### Run Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detection
go test -race ./...
```

### Build Binary

```bash
# Build for current platform
go build -o tactical-engine cmd/main.go

# Build for Linux (production)
GOOS=linux GOARCH=amd64 go build -o tactical-engine-linux cmd/main.go

# Build with optimizations
go build -ldflags="-s -w" -o tactical-engine cmd/main.go
```

---

## Docker Deployment

### Build Image

```bash
docker build -t tactical-engine:latest .
```

### Run with Docker Compose

```yaml
version: '3.8'

services:
  tactical-engine:
    image: tactical-engine:latest
    ports:
      - "8080:8080"
    environment:
      - DEFAULT_STYLE=gegenpressing
      - NATS_URL=nats://nats:4222
      - LOG_LEVEL=info
      - WINDOW_SIZE=30
    depends_on:
      - nats
    restart: unless-stopped

  nats:
    image: nats:latest
    ports:
      - "4222:4222"
      - "8222:8222"
    restart: unless-stopped
```

---

## Performance

### Benchmarks

- **Event Processing:** <5ms per event
- **Alert Generation:** <10ms
- **WebSocket Broadcast:** <2ms
- **End-to-End Latency:** <50ms (Opta → Dashboard)

### Capacity

- **Events/Second:** 1,000+
- **Concurrent WebSocket Clients:** 500+
- **Memory Usage:** ~50MB baseline
- **CPU Usage:** <10% single core at 100 events/sec

### Optimization Tips

1. **Increase Window Size** - Reduces alert frequency
2. **Use NATS Clustering** - Horizontal scaling
3. **Enable Compression** - WebSocket payload compression
4. **Tune GC** - `GOGC=200` for lower GC overhead

---

## Alert Types

### Low Pressing
Triggered when pressing height drops below threshold

```json
{
  "alert_type": "low_pressing",
  "severity": "medium",
  "message": "Pressing height dropped to 52m (target: 65m)",
  "metric_value": 52.0,
  "threshold": 65.0
}
```

### High Directness
Triggered when play becomes too direct

```json
{
  "alert_type": "high_directness",
  "severity": "high",
  "message": "Directness ratio 0.82 exceeds target 0.65",
  "metric_value": 0.82,
  "threshold": 0.65
}
```

### Narrow Width
Triggered when team plays too narrow

```json
{
  "alert_type": "narrow_width",
  "severity": "low",
  "message": "Average width 58m below target 68m",
  "metric_value": 58.0,
  "threshold": 68.0
}
```

---

## Integration with Analytics Service

The tactical engine publishes alerts to NATS, which the Python analytics service consumes for:

1. **Historical Analysis** - Store alerts in PostgreSQL
2. **Pattern Detection** - Identify recurring tactical issues
3. **Player Profiling** - Track individual deviations
4. **Style-Fit Calculation** - Update player tactical scores

### NATS Message Format

```json
{
  "subject": "tactical.alerts.12345",
  "data": {
    "match_id": "12345",
    "alert": { ... },
    "timestamp": "2024-02-15T14:23:45Z"
  }
}
```

---

## Monitoring

### Structured Logging

All logs use JSON format with structured fields:

```json
{
  "level": "info",
  "time": "2024-02-15T14:23:45Z",
  "message": "Tactical alert generated",
  "severity": "medium",
  "type": "low_pressing",
  "metric_value": 52.0
}
```

### Metrics Endpoint

```bash
GET /api/v1/stats
```

Track:
- Events processed
- Alerts generated
- Current window size
- Directness ratio
- Processing latency

---

## Troubleshooting

### NATS Connection Failed

```
WARN NATS unavailable - alerts will only go to WebSocket clients
```

**Solution:** Engine degrades gracefully. Alerts still broadcast via WebSocket.

### High Memory Usage

**Check:** Window size too large
```bash
# Reduce window size
export WINDOW_SIZE=15
```

### Slow Event Processing

**Check:** Enable debug logging
```bash
export LOG_LEVEL=debug
```

**Look for:** Slow alert generation or NATS publish delays

---

## License

MIT License

---

## Related Services

- **Analytics Service** (`/services/analytics`) - Python ML models
- **Dashboard** (`/services/dash`) - React visualization
- **Main README** (`/README.md`) - Platform overview

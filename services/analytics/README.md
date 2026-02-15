# Tactical Intelligence Analytics Service

ML-powered tactical analysis engine providing Style-Fit scoring and xG calculations.

## Features

- **Style-Fit Scoring**: Evaluate players against 6 tactical styles (Gegenpressing, Positional Play, Counter Attack, Vertical Tiki-Taka, Low Block, Maverick)
- **xG Calculation**: Advanced Expected Goals model with contextual factors
- **FastAPI Backend**: Auto-documented REST API with OpenAPI/Swagger
- **Clean Architecture**: Organized into routes, schemas, and services

## Quick Start

### Using uv (Recommended)

```bash
# Install uv if not already installed
curl -LsSf https://astral.sh/uv/install.sh | sh

# Install dependencies
uv pip install -e .

# Run development server
uv run uvicorn main:app --reload --port 8000
```

### Using pip

```bash
pip install -r requirements.txt
python main.py
```

## API Documentation

Once running, visit:
- **Swagger UI**: http://localhost:8000/docs
- **ReDoc**: http://localhost:8000/redoc

## Project Structure

```
services/analytics/
├── main.py                    # FastAPI app entry point
├── routes/                    # API endpoints
│   ├── health.py             # Health check
│   ├── style_fit.py          # Style-Fit endpoints
│   └── xg.py                 # xG endpoints
├── schemas/                   # Request/response models
│   └── requests.py
├── services/                  # Business logic
│   └── models/
│       ├── style_fit.py      # Style-Fit calculator
│       └── xg_model.py       # xG model
├── pyproject.toml            # uv/pip dependencies
└── requirements.txt          # Legacy pip format
```

## Tactical Styles

### 1. Gegenpressing
High-intensity pressing, fast transitions, vertical play

### 2. Positional Play
Possession-based, patient build-up, spatial control

### 3. Counter Attack
Deep defensive block, explosive transitions, direct play

### 4. Vertical Tiki-Taka
Quick passing, progressive movement, high tempo

### 5. Low Block
Defensive solidity, compact shape, counter opportunities

### 6. Maverick (Messi/Cunha Type)
Unconventional positioning, risk-taking, creative freedom
- Players who try things others don't
- High off-ball movement (0.95)
- Lower pass completion (0.55) - accepts risk
- High progressive passes (0.85)

## API Examples

### List All Styles

```bash
curl http://localhost:8000/api/v1/styles
```

### Calculate Style-Fit

```bash
curl -X POST http://localhost:8000/api/v1/style-fit \
  -H "Content-Type: application/json" \
  -d '{
    "style": "maverick",
    "player": {
      "player_id": 10,
      "player_name": "Creative Player",
      "position": "CAM",
      "minutes_played": 900,
      "progressive_passes": 85,
      "off_ball_movement": 95
    }
  }'
```

### Calculate xG

```bash
curl -X POST http://localhost:8000/api/v1/xg \
  -H "Content-Type: application/json" \
  -d '{
    "x": 95.0,
    "y": 36.0,
    "body_part": "right_foot",
    "shot_type": "open_play",
    "defenders_in_cone": 1
  }'
```

## Development

### Run Tests

```bash
uv run pytest
```

### Format Code

```bash
uv run ruff format .
```

### Lint Code

```bash
uv run ruff check .
```

## Docker

```bash
docker build -t tactical-analytics .
docker run -p 8000:8000 tactical-analytics
```

## Environment Variables

```bash
PORT=8000                    # API port (default: 8000)
LOG_LEVEL=info              # Logging level
```

## Data Sources

This service works with:
- **StatsBomb Open Data** (3,000+ matches, FREE)
- **Wyscout Dataset** (1,941 matches, FREE)
- **Metrica Sports** (Tracking data, FREE)
- **Opta F24** (Production, $100k+/year)

See `docs/OPEN_SOURCE_DATA_GUIDE.md` for complete data integration guide.

## License

MIT License

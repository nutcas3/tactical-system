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

This service works with multiple data sources. Instead of paying **$100,000+/year** for Opta, use FREE open-source alternatives for development and testing.

---

# Open-Source Alternatives to Opta F24

## Quick Comparison

| Data Source | Type | Coverage | Cost | Quality | Best For |
|-------------|------|----------|------|---------|----------|
| **StatsBomb Open Data** | Events | 3,000+ matches | FREE | ⭐⭐⭐⭐⭐ | Development, Testing |
| **Wyscout Public Dataset** | Events | 1,941 matches | FREE | ⭐⭐⭐⭐ | Research, Analysis |
| **Metrica Sports Sample** | Events + Tracking | 3 matches | FREE | ⭐⭐⭐⭐⭐ | Tracking data testing |
| **SkillCorner Open Data** | Tracking (25Hz) | 9 matches | FREE | ⭐⭐⭐⭐ | Broadcast tracking |
| **Last Row Liverpool** | Tracking + Ball | 19 goals | FREE | ⭐⭐⭐⭐ | Ball tracking analysis |
| **Opta F24** | Events | All leagues | $100k+/year | ⭐⭐⭐⭐⭐ | Production |

---

## 1. StatsBomb Open Data (Recommended)

**3,000+ matches** with full event data covering World Cups, Champions League, Premier League, La Liga

### Installation

```bash
pip install statsbombpy kloppy

# Or with uv
uv pip install statsbombpy kloppy
```

### Usage

```python
from statsbombpy import sb

# Load competitions
competitions = sb.competitions()

# Load World Cup 2022 matches
matches = sb.matches(competition_id=43, season_id=3)

# Load events for a match
events = sb.events(match_id=3869685)  # World Cup 2022 Final
```

### With Kloppy (Unified API)

```python
from kloppy import statsbomb

dataset = statsbomb.load_open_data(match_id=3869685)

for event in dataset.events:
    print(f"{event.event_type}: {event.coordinates}")
```

### Coordinate System

StatsBomb uses **120 x 80** standardized pitch

```python
# Convert to meters (105m x 68m)
x_meters = (x / 120.0) * 105.0
y_meters = (y / 80.0) * 68.0
```

### Coverage

- 2018 FIFA World Cup (all matches)
- 2022 FIFA World Cup (all matches)
- UEFA Euro 2020, Women's Euro 2022
- Premier League, La Liga, Champions League (select seasons)
- Women's World Cup 2019

### Advantages

✅ Professional-grade event tagging  
✅ 360° freeze frame data  
✅ Best documentation  
✅ Active community  
✅ Direct Opta mapping  

---

## 2. Wyscout Public Dataset

**1,941 matches** from 2017/18 season (top 5 leagues + World Cup 2018)

### Installation

```bash
pip install kloppy
```

### Usage

```python
from kloppy import datasets

# Load default match
dataset = datasets.load("wyscout")

# Load specific match
dataset = datasets.load("wyscout", match_id=2499843)
```

### Coverage

- La Liga 2017/18 (380 matches)
- Serie A 2017/18 (380 matches)
- Bundesliga 2017/18 (306 matches)
- Premier League 2017/18 (380 matches)
- Ligue 1 2017/18 (380 matches)
- FIFA World Cup 2018 (64 matches)

### Advantages

✅ Full season coverage  
✅ Academic credibility  
✅ Player metadata (height, weight, foot)  

---

---

## 3. DataHub Football Collections

**30+ years of data** with daily updates for current 2024/25 season

### Installation

```bash
pip install datapackage
```

### Usage

```python
from datapackage import Package

# Load Premier League data
package = Package('https://datahub.io/core/english-premier-league')
data = package.get_resource('data').read_keyed()

# Access match results
for match in data:
    print(f"{match['Date']}: {match['HomeTeam']} vs {match['AwayTeam']}")
```

### Coverage

- English Premier League (1993/1994 - 2024/2025)
- Spanish La Liga
- Italian Serie A
- German Bundesliga
- French Ligue 1

### Data Points

- Final result (full-time score)
- Half-time result
- Number of corners
- Yellow cards
- Red cards
- Match statistics

### Advantages

✅ **Current season data** (2024/2025)  
✅ **Daily updates** for live results  
✅ **30+ years** of historical data  
✅ **Easy API access**  
✅ **Multiple leagues**  

### Perfect For

- Historical trend analysis
- Model validation with recent data
- League comparison studies
- Basic tactical pattern analysis

---

## 4. FBref Data via SoccerData

**Advanced metrics** for 50+ leagues with current 2024/25 season

### Installation

```bash
pip install soccerdata
```

### Usage

```python
import soccerdata as sd

# Initialize FBref reader
fbref = sd.FBref(leagues="ENG-Premier League", seasons="2024-2025")

# Read team season stats
team_stats = fbref.read_team_season_stats(stat_type="passing")

# Read player season stats  
player_stats = fbref.read_player_season_stats(stat_type="standard")

# Read match schedule
schedule = fbref.read_schedule()

# Read specific match events
events = fbref.read_events(match_id="db261cb0")

# Read shot events with coordinates
shots = fbref.read_shot_events(match_id="db261cb0")
```

### Available Data Types

**Team Statistics:**
- Passing metrics (completion rate, progressive passes)
- Shooting data (xG, shot locations)
- Defensive actions (tackles, interceptions)
- Possession and territory stats

**Player Statistics:**
- Standard stats (goals, assists, minutes)
- Advanced metrics (xG, xA, pressures)
- Position-specific data
- Age and contract information

**Match Data:**
- Event timelines
- Shot maps with coordinates
- Formation changes
- Substitution patterns

### Advantages

✅ **Current data** (2024/2025 season)  
✅ **Advanced metrics** (xG, xA, pressures, possession value)  
✅ **50+ leagues** coverage  
✅ **Player-level** tracking  
✅ **Shot locations** with coordinates  
✅ **Formation data**  

### Perfect For

- Advanced performance analysis
- Player recruitment models
- Tactical system evaluation
- Shot location analysis
- Formation effectiveness studies

---

## 5. Metrica Sports (Best for Tracking)

**3 matches** with 25Hz tracking data + synchronized events

### Installation

```bash
git clone https://github.com/metrica-sports/sample-data.git
pip install kloppy
```

### Usage

```python
from kloppy import metrica

dataset = metrica.load_open_data()

for frame in dataset.frames:
    for player in frame.players:
        print(f"Player {player.jersey_no}: ({player.x}, {player.y})")
```

### Advantages

✅ Real 25Hz tracking data  
✅ FIFA EPTS format  
✅ Synchronized events  
✅ Perfect for pitch control models  

---

## 4. SkillCorner Open Data

**9 matches** with broadcast-derived tracking at 25Hz

```bash
git clone https://github.com/SkillCorner/opendata
```

---

## 5. Last Row - Liverpool Data

**19 goals** with player + ball tracking

```bash
git clone https://github.com/Friends-of-Tracking-Data-FoTD/Last-Row
```

Perfect for xG model training with ball trajectory data.

---

## Universal Loader - Kloppy

Standardizes all data sources with unified API:

```python
from kloppy import statsbomb, wyscout, metrica

# All sources use same API
dataset_sb = statsbomb.load_open_data(match_id=3869685)
dataset_wy = datasets.load("wyscout")
dataset_mt = metrica.load_open_data()

# Unified event types
EventType.PASS
EventType.SHOT
EventType.DUEL
EventType.CARRY
```

---

## Integration with Analytics Service

### Step 1: Install Dependencies

```bash
uv pip install statsbombpy kloppy pandas
```

### Step 2: Load Data

```python
from statsbombpy import sb
from services.models import StyleFitCalculator, TacticalStyle

# Load match events
events = sb.events(match_id=3869685)

# Calculate player metrics from events
player_metrics = calculate_metrics_from_events(events)

# Run Style-Fit analysis
calculator = StyleFitCalculator(TacticalStyle.MAVERICK)
result = calculator.calculate(player_metrics)
```

### Step 3: Train xG Model

```python
from services.models import XGCalculator

# Load shot events from StatsBomb
shots = events[events['type'] == 'Shot']

# Train/validate xG model
xg_calc = XGCalculator()
for shot in shots:
    xg = xg_calc.calculate_xg(shot)
```

---

## Migration Path

### Phase 1: Development (FREE)
Use StatsBomb + Metrica to build and test entire platform

### Phase 2: Validation (FREE)
Process 1,000+ Wyscout matches to validate at scale

### Phase 3: Production (Paid)
Switch to Opta F24 when ready - **code doesn't change, only data source**

---

# Open-Source Alternatives to Opta F24 - Complete Guide

## Overview

Instead of paying **$100,000+/year** for an Opta license, you can test and build your tactical intelligence platform using **FREE, open-source football data** that provides the same event structures and tracking data.

---

## Quick Comparison Table

| Data Source | Type | Coverage | Format | Cost | Quality | Best For |
|-------------|------|----------|--------|------|---------|----------|
| **StatsBomb Open Data** | Events | 3,000+ matches | JSON | FREE | ⭐⭐⭐⭐⭐ | Development, Testing |
| **Wyscout Public Dataset** | Events | 1,941 matches | JSON | FREE | ⭐⭐⭐⭐ | Research, Analysis |
| **Metrica Sports Sample** | Events + Tracking | 3 matches | CSV/JSON | FREE | ⭐⭐⭐⭐⭐ | Tracking data testing |
| **SkillCorner Open Data** | Tracking (25Hz) | 9 matches | JSON | FREE | ⭐⭐⭐⭐ | Broadcast tracking |
| **Last Row Liverpool** | Tracking + Ball | 19 goals | CSV | FREE | ⭐⭐⭐⭐ | Ball tracking analysis |
| **DataHub EPL** | Match Results | 1993-2025 | CSV | FREE | ⭐⭐⭐ | Historical analysis |
| **FBref** | Player/Team Stats | All leagues | CSV/JSON | FREE | ⭐⭐⭐⭐ | Performance metrics |
| **Opta F24** | Events | All leagues | XML/JSON | $100k+/year | ⭐⭐⭐⭐⭐ | Production |

---

## 1. StatsBomb Open Data (Best Overall)

### What You Get

**3,000+ matches** with full event data covering major competitions including World Cup 2018, Champions League, WSL, NWSL, and La Liga

**Coverage:**
- 2018 FIFA World Cup (all matches)
- 2022 FIFA World Cup (all matches)
- UEFA Euro 2020
- UEFA Women's Euro 2022
- Premier League (select seasons)
- La Liga (select seasons)
- Champions League (select matches)
- Women's World Cup 2019

### Access

```bash
git clone https://github.com/statsbomb/open-data.git

# Directory structure:
open-data/
├── data/
│   ├── competitions.json
│   ├── matches/
│   ├── events/
│   ├── lineups/
│   └── three-sixty/
└── doc/
```

### Data Format

```json
{
  "id": "a4a8c17c-098a-4e21-a135-5d0c7a5e8d8e",
  "type": {
    "id": 30,
    "name": "Pass"
  },
  "timestamp": "00:00:03.525",
  "location": [61.0, 40.0],
  "pass": {
    "end_location": [65.8, 38.5],
    "length": 5.3,
    "angle": -0.3,
    "recipient": {
      "id": 5597,
      "name": "Andrés Iniesta Luján"
    }
  },
  "player": {
    "id": 5503,
    "name": "Lionel Andrés Messi Cuccittini"
  }
}
```

### Coordinate System

StatsBomb uses 120 x 80 standardized pitch

**Conversion to meters:**
```python
x_meters = (x / 120.0) * 105.0
y_meters = (y / 80.0) * 68.0
```

### Tools & Libraries

**Python:**
```bash
pip install statsbombpy kloppy

from statsbombpy import sb
competitions = sb.competitions()
matches = sb.matches(competition_id=43, season_id=3)
events = sb.events(match_id=3869685)

from kloppy import statsbomb
dataset = statsbomb.load_open_data(match_id=3869685)
```

**R:**
```r
devtools::install_github("statsbomb/StatsBombR")
library(StatsBombR)

Comp <- FreeCompetitions()
Matches <- FreeMatches(Comp[Comp$competition_id == 43,])
```

### Advantages

1. **Highest Quality** - Professional-grade event tagging
2. **Best Documentation** - Extensive guides and event definitions
3. **Most Coverage** - 3,000+ matches spanning multiple tournaments
4. **360° Data** - Freeze frame data showing all player positions at shot moments
5. **Active Community** - Large user base, regular updates
6. **Direct Opta Mapping** - Event types map closely to Opta F24

### Limitations

- No live data (historical matches only)
- Limited tracking data (only 360° freeze frames)
- No lower league coverage

### Perfect For

- Testing your tactical intelligence platform
- Training ML models (xG, xT, style-fit)
- Building recruitment databases
- Academic research

---

## 2. Wyscout Public Dataset

### What You Get

1,941 matches covering seven major competitions from the 2017/18 season plus 2018 World Cup and 2016 Euro

**Coverage:**
- La Liga 2017/18 (380 matches)
- Serie A 2017/18 (380 matches)
- Bundesliga 2017/18 (306 matches)
- Premier League 2017/18 (380 matches)
- Ligue 1 2017/18 (380 matches)
- FIFA World Cup 2018 (64 matches)
- UEFA Euro 2016 (51 matches)

### Access

```bash
pip install kloppy

from kloppy import datasets
dataset = datasets.load("wyscout")
dataset = datasets.load("wyscout", match_id=2499843)
```

### Data Format

```json
{
  "eventId": 8,
  "eventName": "Pass",
  "teamId": 1609,
  "playerId": 8289,
  "matchPeriod": "1H",
  "eventSec": 0.826294,
  "positions": [
    {"x": 49, "y": 50},
    {"x": 52, "y": 48}
  ],
  "tags": [
    {"id": 1801, "name": "accurate"}
  ]
}
```

### Coordinate System

- **X-axis:** 0-100 (left to right)
- **Y-axis:** 0-100 (bottom to top)
- **Origin:** Bottom-left corner

### Advantages

1. **Full Season Coverage** - Complete 2017/18 seasons of top 5 leagues
2. **Academic Credibility** - Peer-reviewed dataset
3. **Kloppy Integration** - Easy to load and standardize
4. **Player Metadata** - Includes player attributes (height, weight, foot)

### Limitations

- Older data (2017/18 season)
- Less detailed than StatsBomb
- No 360° freeze frames
- Limited documentation

### Perfect For

- Training ML models on large datasets
- Comparing leagues
- Academic research requiring full seasons

---

## 3. Metrica Sports Sample Data (Best for Tracking)

### What You Get

Sample tracking and event data with 3 games in CSV and FIFA EPTS format, showing coordinates at 25Hz

**Files:**
- **Tracking Data:** Player positions at 25Hz (CSV/EPTS)
- **Event Data:** Match events synced with tracking
- **Metadata:** Game information and player IDs

### Access

```bash
git clone https://github.com/metrica-sports/sample-data.git

sample-data/
├── Sample_Game_1/
│   ├── Sample_Game_1_RawTrackingData_Home_Team.csv
│   ├── Sample_Game_1_RawTrackingData_Away_Team.csv
│   └── Sample_Game_1_RawEventsData.csv
├── Sample_Game_2/
├── Sample_Game_3/
└── documentation/
    └── events-definitions.pdf
```

### Tracking Data Format

```csv
Period,Frame,Time,player_x,player_y,player_vx,player_vy
1,1,0.04,0.45,0.55,0.0,0.0
1,2,0.08,0.452,0.548,0.05,-0.05
```

**Coordinate System:**
- **Range:** 0.0 to 1.0 on both axes
- **Origin:** Top-left (0,0)
- **Center:** (0.5, 0.5)
- **Pitch Size:** 105m x 68m

### Tools

```python
from kloppy import metrica

dataset = metrica.load_open_data()

for frame in dataset.frames:
    for player in frame.players:
        print(f"Player {player.jersey_no}: ({player.x}, {player.y})")
```

### Advantages

1. **Real Tracking Data** - Actual 25Hz positional data
2. **Synchronized Events** - Events matched to tracking timestamps
3. **FIFA EPTS Format** - Industry standard format
4. **Quality Documentation** - Detailed event definitions PDF
5. **Research-Ready** - Used in academic papers

### Limitations

- Only 3 matches available
- Anonymous teams/players
- No video access

### Perfect For

- Testing pitch control models
- Developing tracking-based features
- Building pressing intensity algorithms
- Validating tactical analysis code

---

## 4. DataHub Football Collections (NEW)

### What You Get

Comprehensive historical data from **DataHub.io** with daily updates for current seasons

**Available Leagues:**
- English Premier League (1993/1994 - 2024/2025)
- Spanish La Liga
- Italian Serie A
- German Bundesliga
- French Ligue 1

### Access

```bash
# Direct download via API
pip install datapackage

from datapackage import Package
package = Package('https://datahub.io/core/english-premier-league')
data = package.get_resource('data').read_keyed()
```

### Data Format

```csv
Date,HomeTeam,AwayTeam,FTHG,FTAG,FTR,HTHG,HTAG,HTR
2024-08-16,Arsenal,Wolves,2,0,H,1,0,H
2024-08-16,Chelsea,Man City,2,0,H,1,0,H
```

### Key Features

- **Seasons Covered:** 1993/1994 to current season (2024/2025)
- **Daily Updates:** Ensures timely data for matches
- **Data Points:**
  - Final result (full-time score)
  - Half-time result
  - Number of corners
  - Yellow cards
  - Red cards
  - And more statistical insights

### Advantages

1. **Recent Data** - Current 2024/2025 season included
2. **Daily Updates** - Live match results
3. **Long History** - 30+ years of Premier League data
4. **Easy Access** - Direct API and CSV downloads
5. **Multiple Leagues** - All major European leagues

### Limitations

- Basic match results only (no detailed events)
- No player-level data
- No tracking coordinates
- Limited to final scores and basic stats

### Perfect For

- Historical trend analysis
- Model validation with recent data
- League comparison studies
- Basic tactical pattern analysis

---

## 5. FBref Data (NEW)

### What You Get

Comprehensive player and team statistics from **FBref.com** with advanced metrics

**Available Data Types:**
- Team season stats (passing, shooting, defense)
- Team match stats (per-game breakdowns)
- Player season stats (standard, advanced metrics)
- Player match stats (individual game performance)
- Game schedules and fixtures
- Lineups and formations
- Match events and shot locations

### Access

```bash
pip install soccerdata

import soccerdata as sd

# Read team season stats
team_stats = sd.fbref.read_team_season_stats(stat_type="passing")

# Read player season stats  
player_stats = sd.fbref.read_player_season_stats(stat_type="standard")

# Read match schedule
schedule = sd.fbref.read_schedule()

# Read specific match events
events = sd.fbref.read_events(match_id="db261cb0")

# Read shot events
shots = sd.fbref.read_shot_events(match_id="db261cb0")
```

### Data Features

**Team Statistics:**
- Passing metrics (completion rate, progressive passes)
- Shooting data (xG, shot locations)
- Defensive actions (tackles, interceptions)
- Possession and territory stats

**Player Statistics:**
- Standard stats (goals, assists, minutes)
- Advanced metrics (xG, xA, pressures)
- Position-specific data
- Age and contract information

**Match Data:**
- Event timelines
- Shot maps with coordinates
- Formation changes
- Substitution patterns

### Advantages

1. **Current Data** - 2024/2025 season available
2. **Advanced Metrics** - xG, xA, pressures, possession value
3. **Multiple Leagues** - Big 5 European leagues + more
4. **Player-Level** - Individual performance tracking
5. **Shot Locations** - Coordinate-based shot data
6. **Formation Data** - Tactical lineup information

### Limitations

- Requires web scraping (rate limits apply)
- No real-time data (delayed updates)
- Complex data structure
- Requires data cleaning

### Perfect For

- Advanced performance analysis
- Player recruitment models
- Tactical system evaluation
- Shot location analysis
- Formation effectiveness studies

---

## Universal Data Loader - Kloppy

**Kloppy** is the Swiss Army knife for football data - it standardizes all formats:

```bash
pip install kloppy
```

### Supported Data Sources

```python
from kloppy import (
    statsbomb,
    wyscout,
    metrica,
    skillcorner,
    datasets
)

dataset_sb = statsbomb.load_open_data(match_id=3869685)
dataset_wy = datasets.load("wyscout", match_id=2499843)
dataset_mt = metrica.load_open_data()

for event in dataset_sb.events:
    print(f"{event.event_type}: {event.coordinates}")
```

### Unified Event Types

```python
EventType.PASS
EventType.SHOT
EventType.DUEL
EventType.CARRY
EventType.INTERCEPTION
EventType.RECOVERY
```

---

## Recommended Setup for Testing

### Phase 1: Event Data (StatsBomb)

```bash
git clone https://github.com/statsbomb/open-data.git data/statsbomb
pip install kloppy pandas
python test_statsbomb.py
```

### Phase 2: Add Tracking (Metrica)

```bash
git clone https://github.com/metrica-sports/sample-data.git data/metrica
python test_tracking.py
```

### Phase 3: Recent Data (DataHub + FBref)

```bash
pip install soccerdata datapackage
python test_recent_data.py
```

### Phase 4: Production Integration (Opta)

```bash
DATA_SOURCE=opta
OPTA_API_KEY=your_key_here
```

---

## Feature Comparison Matrix

| Feature | StatsBomb | Wyscout | Metrica | DataHub | FBref | Opta F24 |
|---------|-----------|---------|---------|---------|-------|----------|
| **Event Data** | ✅ Elite | ✅ Good | ✅ Basic | ❌ | ✅ Good | ✅ Elite |
| **Tracking Data** | ⚠️ 360° only | ❌ | ✅ Full 25Hz | ❌ | ❌ | ✅ Full 25Hz |
| **Ball Tracking** | ❌ | ❌ | ✅ | ❌ | ❌ | ✅ |
| **Player Names** | ✅ | ✅ | ❌ Anonymous | ❌ | ✅ | ✅ |
| **Recent Data** | ⚠️ 2022 | ❌ 2018 | ❌ Sample | ✅ 2024/25 | ✅ 2024/25 | ✅ Live |
| **Competitions** | 15+ | 7 | Anonymous | 5+ | 50+ | All |
| **Matches** | 3,000+ | 1,941 | 3 | 10,000+ | Unlimited | Unlimited |
| **Event Types** | 50+ | 30+ | 20+ | N/A | 30+ | 100+ |
| **xG Data** | ✅ Included | ❌ | ❌ | ❌ | ✅ Advanced | ✅ Included |
| **Advanced Metrics** | ✅ | ❌ | ❌ | ❌ | ✅ xG, xA, Pressures | ✅ |
| **Documentation** | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| **Update Frequency** | Regular | Static | Static | Daily | Weekly | Real-time |
| **Cost** | FREE | FREE | FREE | FREE | FREE | $100k+/yr |

---

## Migration Path: Free → Professional

### Stage 1: Development (Months 1-2)
**Use:** StatsBomb + Metrica
- Build entire platform
- Test all features
- Train ML models
- Validate architecture

### Stage 2: Testing (Month 3)
**Use:** StatsBomb + Wyscout + DataHub
- Process 1,000+ matches
- Load test system
- Optimize performance
- Validate with recent 2024/25 data

### Stage 3: Advanced Features (Month 4)
**Use:** FBref + DataHub
- Add advanced metrics (xG, xA, pressures)
- Test with current season data
- Validate shot location models
- Build recruitment features

### Stage 4: Production (Month 5+)
**Use:** Opta F24 (when licensed)
- Swap data source (config change only)
- Add real-time feeds
- Deploy to production
- Go live for match days

**Key Benefit:** Your code never changes - only the data source switches!

---

## Quick Links

### Official Repositories
- **StatsBomb:** https://github.com/statsbomb/open-data
- **Wyscout:** https://github.com/koenvo/wyscout-soccer-match-event-dataset
- **Metrica:** https://github.com/metrica-sports/sample-data
- **SkillCorner:** https://github.com/SkillCorner/opendata
- **Kloppy:** https://github.com/PySport/kloppy
- **DataHub Football:** https://datahub.io/collections/football
- **SoccerData (FBref):** https://github.com/probberechts/soccerdata

### Learning Resources
- **StatsBomb Resource Centre:** https://statsbomb.com/resource-centre
- **Kloppy Documentation:** https://kloppy.pysport.org
- **Friends of Tracking:** https://www.youtube.com/@friendsoftracking4358
- **Soccermatics Tutorials:** https://soccermatics.readthedocs.io
- **DataHub Documentation:** https://datahub.io/docs
- **FBref via SoccerData:** https://soccerdata.readthedocs.io/en/latest/datasources/FBref.html

### Community
- **StatsBomb Slack:** https://statsbomb.com/slack
- **Soccer Analytics Discord:** https://discord.gg/socceranalytics
- **r/SoccerAnalytics:** https://reddit.com/r/socceranalytics

---

## Summary

**For your tactical intelligence platform:**

1. **Start with StatsBomb** - Best quality, most matches, great documentation
2. **Add Metrica for tracking** - Test pitch control and pressing algorithms
3. **Use Kloppy everywhere** - Unified API across all sources
4. **Validate with DataHub** - Test on recent 2024/25 season data
5. **Enhance with FBref** - Add advanced metrics and current player stats
6. **Deploy with Opta** - When ready and budget approved

**Total Cost to Build & Test:** **$0**  
**Time to Production Data:** Whenever you're ready (months, not years)

**The open-source ecosystem gives you everything you need to build a world-class system before investing a single dollar in data licenses.**

---

## License

MIT License

from typing import List, Optional
from fastapi import APIRouter, HTTPException, Query
from pydantic import BaseModel

from services.data import UnifiedDataAdapter, DataSource

router = APIRouter(prefix="/data", tags=["data-sources"])

# Global adapter instance
adapter = UnifiedDataAdapter()


class DataSourceInfo(BaseModel):
    source: str
    name: str
    type: str
    coverage: str
    cost: str
    quality: str


class MatchEventsRequest(BaseModel):
    match_id: str
    source: Optional[str] = "statsbomb"


class ShotDataRequest(BaseModel):
    match_id: str
    source: Optional[str] = "statsbomb"


class TeamStatsRequest(BaseModel):
    team: str
    league: Optional[str] = None
    season: Optional[str] = None
    source: Optional[str] = "datahub"


class PlayerStatsRequest(BaseModel):
    player_name: Optional[str] = None
    team: Optional[str] = None
    source: Optional[str] = "fbref"


class FBrefInitRequest(BaseModel):
    leagues: List[str] = ["ENG-Premier League"]
    seasons: List[str] = ["2024-2025"]


@router.get("/sources", summary="List available data sources", response_model=List[str])
async def list_data_sources():
    return adapter.get_available_sources()


@router.get("/sources/compare", summary="Compare data sources")
async def compare_data_sources():
    comparison = adapter.compare_sources()
    return comparison.to_dict('records')


@router.get("/sources/{source}/info", summary="Get data source information", response_model=DataSourceInfo)
async def get_source_info(source: str):
    try:
        source_enum = DataSource(source)
        info = adapter.get_source_info(source_enum)
        
        if not info:
            raise HTTPException(status_code=404, detail=f"Source '{source}' not found")
        
        return {
            "source": source,
            **info
        }
    except ValueError:
        raise HTTPException(status_code=400, detail=f"Invalid source: {source}")


@router.post("/fbref/initialize", summary="Initialize FBref loader")
async def initialize_fbref(request: FBrefInitRequest):
    try:
        adapter.initialize_fbref(leagues=request.leagues, seasons=request.seasons)
        return {
            "status": "initialized",
            "leagues": request.leagues,
            "seasons": request.seasons
        }
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to initialize FBref: {str(e)}")


@router.get("/statsbomb/competitions", summary="Get StatsBomb competitions")
async def get_statsbomb_competitions():
    try:
        competitions = adapter.search_competitions(source=DataSource.STATSBOMB)
        return competitions.to_dict('records')
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch competitions: {str(e)}")


@router.get("/statsbomb/matches", summary="Get StatsBomb matches")
async def get_statsbomb_matches(
    competition_id: int = Query(..., description="Competition ID"),
    season_id: int = Query(..., description="Season ID")
):
    try:
        matches = adapter.statsbomb.get_matches(competition_id, season_id)
        return matches.to_dict('records')
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch matches: {str(e)}")


@router.post("/events", summary="Get match events")
async def get_match_events(request: MatchEventsRequest):
    try:
        source = DataSource(request.source)
        events = adapter.get_match_events(request.match_id, source=source)
        
        # Limit response size
        if len(events) > 1000:
            return {
                "match_id": request.match_id,
                "source": request.source,
                "total_events": len(events),
                "events": events.head(1000).to_dict('records'),
                "note": "Response limited to first 1000 events"
            }
        
        return {
            "match_id": request.match_id,
            "source": request.source,
            "total_events": len(events),
            "events": events.to_dict('records')
        }
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch events: {str(e)}")


@router.post("/shots", summary="Get shot data for xG analysis")
async def get_shot_data(request: ShotDataRequest):
    try:
        source = DataSource(request.source)
        shots = adapter.get_shot_data(request.match_id, source=source)
        
        return {
            "match_id": request.match_id,
            "source": request.source,
            "total_shots": len(shots),
            "shots": shots
        }
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch shot data: {str(e)}")


@router.post("/team/stats", summary="Get team statistics")
async def get_team_stats(request: TeamStatsRequest):
    try:
        source = DataSource(request.source)
        stats = adapter.get_team_stats(
            team=request.team,
            league=request.league,
            season=request.season,
            source=source
        )
        
        return {
            "team": request.team,
            "league": request.league,
            "season": request.season,
            "source": request.source,
            "stats": stats
        }
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch team stats: {str(e)}")


@router.post("/player/stats", summary="Get player statistics")
async def get_player_stats(request: PlayerStatsRequest):
    try:
        source = DataSource(request.source)
        stats = adapter.get_player_stats(
            player_name=request.player_name,
            team=request.team,
            source=source
        )
        
        return {
            "player_name": request.player_name,
            "team": request.team,
            "source": request.source,
            "total_players": len(stats),
            "stats": stats.to_dict('records')
        }
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch player stats: {str(e)}")


@router.get("/datahub/league-table", summary="Get league standings")
async def get_league_table(
    league: str = Query(..., description="League name (premier_league, la_liga, etc.)"),
    season: Optional[str] = Query(None, description="Season (e.g., 2024-2025)")
):
    try:
        table = adapter.get_league_table(league, season, source=DataSource.DATAHUB)
        
        return {
            "league": league,
            "season": season or "all",
            "standings": table.to_dict('records')
        }
    except ValueError as e:
        raise HTTPException(status_code=400, detail=str(e))
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch league table: {str(e)}")


@router.get("/datahub/team-form", summary="Get team recent form")
async def get_team_form(
    league: str = Query(..., description="League name"),
    team: str = Query(..., description="Team name"),
    n_matches: int = Query(5, description="Number of recent matches", ge=1, le=20)
):
    try:
        form = adapter.datahub.get_recent_form(league, team, n_matches)
        
        return {
            "league": league,
            "team": team,
            "matches": n_matches,
            "form": form,
            "form_string": "".join(form)
        }
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch team form: {str(e)}")


@router.get("/fbref/top-scorers", summary="Get top scorers")
async def get_top_scorers(
    n: int = Query(10, description="Number of top scorers", ge=1, le=50)
):
    try:
        if adapter.fbref is None:
            raise HTTPException(
                status_code=400,
                detail="FBref not initialized. Call /data/fbref/initialize first."
            )
        
        scorers = adapter.fbref.get_top_scorers(n)
        
        return {
            "count": len(scorers),
            "scorers": scorers.to_dict('records')
        }
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch top scorers: {str(e)}")


@router.get("/fbref/xg-performance", summary="Get team xG performance")
async def get_xg_performance():
    try:
        if adapter.fbref is None:
            raise HTTPException(
                status_code=400,
                detail="FBref not initialized. Call /data/fbref/initialize first."
            )
        
        performance = adapter.fbref.get_team_xg_performance()
        
        return {
            "teams": performance.to_dict('records')
        }
    except HTTPException:
        raise
    except Exception as e:
        raise HTTPException(status_code=500, detail=f"Failed to fetch xG performance: {str(e)}")


@router.get("/health", summary="Data sources health check")
async def data_sources_health():
    health = {
        "statsbomb": "available",
        "datahub": "available",
        "fbref": "initialized" if adapter.fbref is not None else "not_initialized",
        "active_source": adapter.get_active_source().value
    }
    
    return health

from typing import List
from fastapi import APIRouter, HTTPException

from schemas import StyleFitRequest, BatchStyleFitRequest, PlayerMetricsRequest
from services.models import StyleFitCalculator, TacticalStyle, PlayerMetrics, STYLE_PROFILES

router = APIRouter(prefix="/api/v1", tags=["style-fit"])


@router.get("/styles", summary="List all tactical styles", response_description="Dictionary of available tactical styles with their weight profiles")
async def list_styles():
    """
    List all available tactical styles with their weight profiles.
    
    Returns a dictionary containing all tactical styles (Gegenpressing, Positional Play, 
    Counter Attack, Vertical Tiki-Taka, Low Block, Maverick) with their respective 
    weight configurations for each metric.
    """
    styles = {}
    for style_enum, profile in STYLE_PROFILES.items():
        styles[style_enum.value] = {
            "name": profile.name,
            "weights": {
                "pressing_intensity": profile.pressing_intensity,
                "sprint_distance": profile.sprint_distance,
                "high_intensity_runs": profile.high_intensity_runs,
                "pass_completion": profile.pass_completion,
                "progressive_passes": profile.progressive_passes,
                "vertical_passes": profile.vertical_passes,
                "defensive_height": profile.defensive_height,
                "transition_speed": profile.transition_speed,
                "width_usage": profile.width_usage,
                "space_occupation": profile.space_occupation,
                "off_ball_movement": profile.off_ball_movement,
            },
        }
    return {"styles": styles}


@router.post("/style-fit", summary="Calculate Style-Fit score for a player", response_description="Style-Fit score with breakdown")
async def calculate_style_fit(request: StyleFitRequest):
    """
    Calculate Style-Fit Score for a single player against a tactical style.
    
    Evaluates how well a player's metrics align with the requirements of a specific
    tactical style (e.g., Gegenpressing, Maverick). Returns a score from 0-100 with
    detailed breakdown of individual metric contributions.
    
    - **style**: Tactical style name (gegenpressing, positional_play, counter_attack, vertical_tiki_taka, low_block, maverick)
    - **player**: Player metrics including physical output, passing stats, and tactical positioning
    """
    try:
        style_enum = TacticalStyle(request.style)
    except ValueError:
        raise HTTPException(
            status_code=400,
            detail=f"Unknown style '{request.style}'. Valid: {[s.value for s in TacticalStyle]}",
        )

    calculator = StyleFitCalculator(style_enum)
    player = _to_player_metrics(request.player)
    result = calculator.calculate_score(player)
    return result


@router.post("/style-fit/batch", summary="Calculate Style-Fit for multiple players", response_description="Sorted list of Style-Fit scores")
async def calculate_batch_style_fit(request: BatchStyleFitRequest):
    """
    Calculate Style-Fit Scores for multiple players, sorted by score.
    
    Batch endpoint for evaluating multiple players against a single tactical style.
    Useful for recruitment analysis and squad assessment. Results are automatically
    sorted from highest to lowest fit score.
    
    - **style**: Tactical style to evaluate against
    - **players**: List of player metrics to evaluate
    """
    try:
        style_enum = TacticalStyle(request.style)
    except ValueError:
        raise HTTPException(
            status_code=400,
            detail=f"Unknown style '{request.style}'. Valid: {[s.value for s in TacticalStyle]}",
        )

    calculator = StyleFitCalculator(style_enum)
    results = []
    for p in request.players:
        player = _to_player_metrics(p)
        result = calculator.calculate_score(player)
        results.append(result)

    results.sort(key=lambda r: r["style_fit_score"], reverse=True)
    return {"style": request.style, "count": len(results), "results": results}


def _to_player_metrics(req: PlayerMetricsRequest) -> PlayerMetrics:
    return PlayerMetrics(
        player_id=req.player_id,
        player_name=req.player_name,
        position=req.position,
        minutes_played=req.minutes_played,
        total_distance=req.total_distance,
        sprint_distance=req.sprint_distance,
        high_intensity_distance=req.high_intensity_distance,
        top_speed=req.top_speed,
        passes_completed=req.passes_completed,
        passes_attempted=req.passes_attempted,
        progressive_passes=req.progressive_passes,
        vertical_passes=req.vertical_passes,
        key_passes=req.key_passes,
        pressures=req.pressures,
        tackles=req.tackles,
        interceptions=req.interceptions,
        avg_defensive_line=req.avg_defensive_line,
        xT_generation=req.xT_generation,
        pitch_control_added=req.pitch_control_added,
        transition_speed_avg=req.transition_speed_avg,
        width_occupation=req.width_occupation,
    )

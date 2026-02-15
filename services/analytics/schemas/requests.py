from typing import List
from pydantic import BaseModel, Field


class PlayerMetricsRequest(BaseModel):
    player_id: int
    player_name: str
    position: str = "MF"
    minutes_played: int = 900
    total_distance: float = 0.0
    sprint_distance: float = 0.0
    high_intensity_distance: float = 0.0
    top_speed: float = 0.0
    passes_completed: int = 0
    passes_attempted: int = 0
    progressive_passes: int = 0
    vertical_passes: int = 0
    key_passes: int = 0
    pressures: int = 0
    tackles: int = 0
    interceptions: int = 0
    avg_defensive_line: float = 50.0
    xT_generation: float = 0.0
    pitch_control_added: float = 0.0
    transition_speed_avg: float = 5.0
    width_occupation: float = 45.0


class StyleFitRequest(BaseModel):
    style: str = Field(
        ...,
        description="Tactical style: gegenpressing, positional_play, counter_attack, vertical_tiki_taka, low_block"
    )
    player: PlayerMetricsRequest


class BatchStyleFitRequest(BaseModel):
    style: str
    players: List[PlayerMetricsRequest]


class ShotRequest(BaseModel):
    x: float = Field(..., ge=0, le=105)
    y: float = Field(..., ge=0, le=68)
    body_part: str = "right_foot"
    shot_type: str = "open_play"
    is_first_time: bool = False
    defenders_in_cone: int = 1
    gk_position_x: float = 104.5
    gk_position_y: float = 34.0
    assist_type: str = "none"
    game_state: int = 0

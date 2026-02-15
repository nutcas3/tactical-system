from typing import List
from fastapi import APIRouter

from schemas import ShotRequest
from services.models import XGCalculator, ShotEvent

router = APIRouter(prefix="/api/v1", tags=["xg"])

xg_calculator = XGCalculator()


@router.post("/xg")
async def calculate_xg(request: ShotRequest):
    shot = ShotEvent(
        x=request.x,
        y=request.y,
        body_part=request.body_part,
        shot_type=request.shot_type,
        is_first_time=request.is_first_time,
        defenders_in_cone=request.defenders_in_cone,
        gk_position_x=request.gk_position_x,
        gk_position_y=request.gk_position_y,
        assist_type=request.assist_type,
        game_state=request.game_state,
    )
    return xg_calculator.calculate_xg(shot)


@router.post("/xg/batch")
async def calculate_batch_xg(shots: List[ShotRequest]):
    results = []
    total_xg = 0.0
    for s in shots:
        shot = ShotEvent(
            x=s.x,
            y=s.y,
            body_part=s.body_part,
            shot_type=s.shot_type,
            is_first_time=s.is_first_time,
            defenders_in_cone=s.defenders_in_cone,
            gk_position_x=s.gk_position_x,
            gk_position_y=s.gk_position_y,
            assist_type=s.assist_type,
            game_state=s.game_state,
        )
        result = xg_calculator.calculate_xg(shot)
        total_xg += result["xg"]
        results.append(result)

    return {"total_xg": round(total_xg, 4), "shots": len(results), "results": results}

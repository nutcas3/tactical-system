import math
from dataclasses import dataclass
from typing import Dict, Optional


@dataclass
class ShotEvent:
    x: float
    y: float
    body_part: str
    shot_type: str
    is_first_time: bool
    defenders_in_cone: int
    gk_position_x: float
    gk_position_y: float
    assist_type: str
    game_state: int


# Goal dimensions (standard: 7.32m wide, 2.44m high)
GOAL_WIDTH = 7.32
GOAL_CENTER_Y = 34.0  # Center of pitch width
GOAL_X = 105.0        # Goal line x-coordinate


class XGCalculator:
    # Feature coefficients (approximating a trained logistic regression)
    COEFFICIENTS = {
        "intercept": -3.19,
        "distance": -0.095,
        "angle": 0.030,
        "is_header": -0.70,
        "is_first_time": 0.18,
        "defenders_blocking": -0.28,
        "gk_distance_to_optimal": 0.12,
        "is_counter": 0.25,
        "is_set_piece": -0.10,
        "is_penalty": 2.80,
        "through_ball_assist": 0.35,
        "cross_assist": -0.15,
        "cutback_assist": 0.45,
        "big_chance": 0.60,
    }

    def calculate_xg(self, shot: ShotEvent) -> Dict:
        distance = self._distance_to_goal(shot.x, shot.y)
        angle = self._goal_angle(shot.x, shot.y)
        gk_dist = self._gk_distance_to_optimal(shot, distance)

        log_odds = self.COEFFICIENTS["intercept"]
        log_odds += self.COEFFICIENTS["distance"] * distance
        log_odds += self.COEFFICIENTS["angle"] * angle
        log_odds += self.COEFFICIENTS["is_header"] * (1 if shot.body_part == "head" else 0)
        log_odds += self.COEFFICIENTS["is_first_time"] * (1 if shot.is_first_time else 0)
        log_odds += self.COEFFICIENTS["defenders_blocking"] * shot.defenders_in_cone
        log_odds += self.COEFFICIENTS["gk_distance_to_optimal"] * gk_dist
        log_odds += self.COEFFICIENTS["is_counter"] * (1 if shot.shot_type == "counter" else 0)
        log_odds += self.COEFFICIENTS["is_set_piece"] * (1 if shot.shot_type == "set_piece" else 0)
        log_odds += self.COEFFICIENTS["is_penalty"] * (1 if shot.shot_type == "penalty" else 0)
        log_odds += self.COEFFICIENTS["through_ball_assist"] * (1 if shot.assist_type == "through_ball" else 0)
        log_odds += self.COEFFICIENTS["cross_assist"] * (1 if shot.assist_type == "cross" else 0)
        log_odds += self.COEFFICIENTS["cutback_assist"] * (1 if shot.assist_type == "cutback" else 0)

        is_big_chance = distance < 12 and angle > 25 and shot.defenders_in_cone <= 1
        log_odds += self.COEFFICIENTS["big_chance"] * (1 if is_big_chance else 0)

        xg = 1.0 / (1.0 + math.exp(-log_odds))
        xg = max(0.01, min(0.98, xg))

        return {
            "xg": round(xg, 4),
            "distance_to_goal": round(distance, 1),
            "goal_angle": round(angle, 1),
            "is_big_chance": is_big_chance,
            "shot_quality": self._classify_quality(xg),
            "features": {
                "distance": round(distance, 1),
                "angle": round(angle, 1),
                "body_part": shot.body_part,
                "defenders": shot.defenders_in_cone,
                "assist_type": shot.assist_type,
            },
        }

    def _distance_to_goal(self, x: float, y: float) -> float:
        return math.sqrt((GOAL_X - x) ** 2 + (GOAL_CENTER_Y - y) ** 2)

    def _goal_angle(self, x: float, y: float) -> float:
        post_left_y = GOAL_CENTER_Y - GOAL_WIDTH / 2
        post_right_y = GOAL_CENTER_Y + GOAL_WIDTH / 2

        dx = GOAL_X - x

        angle_left = math.atan2(post_left_y - y, dx)
        angle_right = math.atan2(post_right_y - y, dx)

        visible_angle = abs(angle_right - angle_left) * 180.0 / math.pi
        return max(0.1, visible_angle)

    def _gk_distance_to_optimal(self, shot: ShotEvent, distance: float) -> float:
        if distance < 1:
            return 0.0

        optimal_y = GOAL_CENTER_Y
        gk_offset = abs(shot.gk_position_y - optimal_y)
        return min(gk_offset, 5.0)

    def _classify_quality(self, xg: float) -> str:
        if xg >= 0.50:
            return "BIG_CHANCE"
        elif xg >= 0.20:
            return "GOOD_CHANCE"
        elif xg >= 0.08:
            return "DECENT_CHANCE"
        else:
            return "LOW_QUALITY"


if __name__ == "__main__":
    calc = XGCalculator()

    shot1 = ShotEvent(
        x=95.0, y=36.0,
        body_part="right_foot",
        shot_type="open_play",
        is_first_time=True,
        defenders_in_cone=1,
        gk_position_x=104.0, gk_position_y=34.0,
        assist_type="through_ball",
        game_state=0,
    )

    shot2 = ShotEvent(
        x=80.0, y=30.0,
        body_part="head",
        shot_type="set_piece",
        is_first_time=False,
        defenders_in_cone=3,
        gk_position_x=104.5, gk_position_y=34.0,
        assist_type="cross",
        game_state=-1,
    )

    shot3 = ShotEvent(
        x=93.0, y=34.0,
        body_part="right_foot",
        shot_type="penalty",
        is_first_time=False,
        defenders_in_cone=0,
        gk_position_x=104.8, gk_position_y=34.0,
        assist_type="none",
        game_state=0,
    )

    for i, shot in enumerate([shot1, shot2, shot3], 1):
        result = calc.calculate_xg(shot)
        print(f"\nShot {i}: xG = {result['xg']:.4f} ({result['shot_quality']})")
        print(f"  Distance: {result['distance_to_goal']}m, Angle: {result['goal_angle']}°")
        print(f"  Big chance: {result['is_big_chance']}")

import math
from dataclasses import dataclass, field
from typing import Dict, List, Optional, Tuple
from enum import Enum


class TacticalStyle(Enum):
    GEGENPRESSING = "gegenpressing"
    POSITIONAL_PLAY = "positional_play"
    COUNTER_ATTACK = "counter_attack"
    VERTICAL_TIKI_TAKA = "vertical_tiki_taka"
    LOW_BLOCK = "low_block"
    MAVERICK = "maverick"


@dataclass
class StyleProfile:
    """Weighted importance of tactical metrics for a playing style (0.0-1.0)"""
    name: str
    pressing_intensity: float
    sprint_distance: float
    high_intensity_runs: float
    pass_completion: float
    progressive_passes: float
    vertical_passes: float
    defensive_height: float
    transition_speed: float
    width_usage: float
    space_occupation: float
    off_ball_movement: float


STYLE_PROFILES: Dict[TacticalStyle, StyleProfile] = {
    TacticalStyle.GEGENPRESSING: StyleProfile(
        name="Gegenpressing",
        pressing_intensity=0.95,
        sprint_distance=0.85,
        high_intensity_runs=0.90,
        pass_completion=0.60,
        progressive_passes=0.75,
        vertical_passes=0.85,
        defensive_height=0.90,
        transition_speed=0.95,
        width_usage=0.80,
        space_occupation=0.70,
        off_ball_movement=0.85,
    ),
    TacticalStyle.POSITIONAL_PLAY: StyleProfile(
        name="Positional Play",
        pressing_intensity=0.70,
        sprint_distance=0.60,
        high_intensity_runs=0.65,
        pass_completion=0.95,
        progressive_passes=0.85,
        vertical_passes=0.60,
        defensive_height=0.75,
        transition_speed=0.70,
        width_usage=0.95,
        space_occupation=0.95,
        off_ball_movement=0.90,
    ),
    TacticalStyle.COUNTER_ATTACK: StyleProfile(
        name="Counter Attack",
        pressing_intensity=0.50,
        sprint_distance=0.95,
        high_intensity_runs=0.90,
        pass_completion=0.65,
        progressive_passes=0.90,
        vertical_passes=0.95,
        defensive_height=0.40,
        transition_speed=0.95,
        width_usage=0.70,
        space_occupation=0.60,
        off_ball_movement=0.85,
    ),
    TacticalStyle.VERTICAL_TIKI_TAKA: StyleProfile(
        name="Vertical Tiki-Taka",
        pressing_intensity=0.80,
        sprint_distance=0.70,
        high_intensity_runs=0.75,
        pass_completion=0.90,
        progressive_passes=0.95,
        vertical_passes=0.90,
        defensive_height=0.80,
        transition_speed=0.85,
        width_usage=0.85,
        space_occupation=0.90,
        off_ball_movement=0.95,
    ),
    TacticalStyle.LOW_BLOCK: StyleProfile(
        name="Low Block",
        pressing_intensity=0.30,
        sprint_distance=0.50,
        high_intensity_runs=0.45,
        pass_completion=0.70,
        progressive_passes=0.60,
        vertical_passes=0.50,
        defensive_height=0.20,
        transition_speed=0.80,
        width_usage=0.50,
        space_occupation=0.85,
        off_ball_movement=0.60,
    ),
    TacticalStyle.MAVERICK: StyleProfile(
        name="Maverick - Messi/Cunha Type",
        pressing_intensity=0.65,
        sprint_distance=0.80,
        high_intensity_runs=0.75,
        pass_completion=0.55,
        progressive_passes=0.85,
        vertical_passes=0.80,
        defensive_height=0.60,
        transition_speed=0.90,
        width_usage=0.70,
        space_occupation=0.50,
        off_ball_movement=0.95,
    ),
}


@dataclass
class PlayerMetrics:
    """Raw performance data from Opta/StatsBomb/GPS feeds"""
    player_id: int
    player_name: str
    position: str = "MF"
    minutes_played: int = 0

    # Physical Output (GPS wearables)
    total_distance: float = 0.0       # kilometers
    sprint_distance: float = 0.0      # meters
    high_intensity_distance: float = 0.0  # meters
    top_speed: float = 0.0            # km/h

    # Technical Actions (F24 event data)
    passes_completed: int = 0
    passes_attempted: int = 0
    progressive_passes: int = 0
    vertical_passes: int = 0
    key_passes: int = 0

    # Defensive Actions
    pressures: int = 0
    tackles: int = 0
    interceptions: int = 0
    avg_defensive_line: float = 0.0   # Average Y-coordinate (0-105m)

    # Advanced Metrics
    xT_generation: float = 0.0
    pitch_control_added: float = 0.0
    transition_speed_avg: float = 0.0  # Seconds from loss to press
    width_occupation: float = 0.0      # Meters of horizontal space used


# League-average benchmarks for per-90 normalization
LEAGUE_BENCHMARKS = {
    "pressing_intensity": {"mean": 20.0, "std": 6.0},
    "sprint_distance": {"mean": 600.0, "std": 200.0},
    "high_intensity_runs": {"mean": 400.0, "std": 150.0},
    "pass_completion": {"mean": 82.0, "std": 8.0},
    "progressive_passes": {"mean": 5.0, "std": 2.5},
    "vertical_passes": {"mean": 15.0, "std": 5.0},
    "defensive_height": {"mean": 50.0, "std": 12.0},
    "transition_speed": {"mean": 5.0, "std": 2.0},
    "width_usage": {"mean": 45.0, "std": 12.0},
    "space_occupation": {"mean": 0.5, "std": 0.2},
    "off_ball_movement": {"mean": 8.0, "std": 3.0},
}


class StyleFitCalculator:

    def __init__(self, style: TacticalStyle):
        self.style = style
        self.profile = STYLE_PROFILES[style]

    def calculate_score(self, player: PlayerMetrics) -> Dict:
        """Calculate the Style-Fit Score for a player"""
        per90 = max(player.minutes_played / 90.0, 1.0)

        # Extract and normalize raw metrics
        raw_metrics = self._extract_raw_metrics(player, per90)

        # Calculate z-scores against league benchmarks
        z_scores = self._calculate_z_scores(raw_metrics)

        # Convert z-scores to percentiles (0-100)
        percentiles = self._z_to_percentile(z_scores)

        # Apply style weights
        weighted_scores = self._apply_style_weights(percentiles)

        # Calculate final composite score
        total_weight = sum(self._get_weights().values())
        weighted_sum = sum(weighted_scores.values())
        style_fit_score = min(100.0, max(0.0, weighted_sum / total_weight))

        # Determine grade
        grade = self._determine_grade(style_fit_score)

        # Identify strengths and weaknesses
        strengths, weaknesses = self._identify_strengths_weaknesses(percentiles)

        return {
            "player_id": player.player_id,
            "player_name": player.player_name,
            "position": player.position,
            "style": self.profile.name,
            "style_fit_score": round(style_fit_score, 1),
            "grade": grade,
            "percentiles": {k: round(v, 1) for k, v in percentiles.items()},
            "weighted_scores": {k: round(v, 2) for k, v in weighted_scores.items()},
            "strengths": strengths,
            "weaknesses": weaknesses,
            "recommendation": self._generate_recommendation(style_fit_score, strengths, weaknesses),
        }

    def _extract_raw_metrics(self, player: PlayerMetrics, per90: float) -> Dict[str, float]:
        pass_pct = (
            (player.passes_completed / player.passes_attempted * 100)
            if player.passes_attempted > 0
            else 0.0
        )

        return {
            "pressing_intensity": player.pressures / per90,
            "sprint_distance": player.sprint_distance / per90,
            "high_intensity_runs": player.high_intensity_distance / per90,
            "pass_completion": pass_pct,
            "progressive_passes": player.progressive_passes / per90,
            "vertical_passes": player.vertical_passes / per90,
            "defensive_height": player.avg_defensive_line,
            "transition_speed": max(0.1, player.transition_speed_avg),
            "width_usage": player.width_occupation,
            "space_occupation": player.pitch_control_added,
            "off_ball_movement": player.xT_generation / per90,
        }

    def _calculate_z_scores(self, raw: Dict[str, float]) -> Dict[str, float]:
        z_scores = {}
        for metric, value in raw.items():
            bench = LEAGUE_BENCHMARKS.get(metric, {"mean": 50.0, "std": 15.0})
            std = bench["std"] if bench["std"] > 0 else 1.0

            z = (value - bench["mean"]) / std

            # Transition speed is inverted (lower = better)
            if metric == "transition_speed":
                z = -z

            z_scores[metric] = z
        return z_scores

    def _z_to_percentile(self, z_scores: Dict[str, float]) -> Dict[str, float]:
        """Convert z-scores to 0-100 percentiles using a sigmoid approximation"""
        percentiles = {}
        for metric, z in z_scores.items():
            # Sigmoid approximation of normal CDF, scaled to 0-100
            percentile = 100.0 / (1.0 + math.exp(-1.7 * z))
            percentiles[metric] = min(99.0, max(1.0, percentile))
        return percentiles

    def _get_weights(self) -> Dict[str, float]:
        return {
            "pressing_intensity": self.profile.pressing_intensity,
            "sprint_distance": self.profile.sprint_distance,
            "high_intensity_runs": self.profile.high_intensity_runs,
            "pass_completion": self.profile.pass_completion,
            "progressive_passes": self.profile.progressive_passes,
            "vertical_passes": self.profile.vertical_passes,
            "defensive_height": self.profile.defensive_height,
            "transition_speed": self.profile.transition_speed,
            "width_usage": self.profile.width_usage,
            "space_occupation": self.profile.space_occupation,
            "off_ball_movement": self.profile.off_ball_movement,
        }

    def _apply_style_weights(self, percentiles: Dict[str, float]) -> Dict[str, float]:
        weights = self._get_weights()
        return {
            metric: percentiles.get(metric, 50.0) * weights.get(metric, 0.5)
            for metric in percentiles
        }

    def _determine_grade(self, score: float) -> str:
        if score >= 90:
            return "A+ - Elite Fit"
        elif score >= 85:
            return "A - Excellent Fit"
        elif score >= 75:
            return "B - Strong Fit"
        elif score >= 65:
            return "C - Acceptable Fit"
        elif score >= 55:
            return "D - Marginal Fit"
        else:
            return "F - Poor Fit"

    def _identify_strengths_weaknesses(
        self, percentiles: Dict[str, float]
    ) -> Tuple[List[str], List[str]]:
        weights = self._get_weights()

        # Only consider metrics that matter for this style (weight > 0.7)
        important = {k: v for k, v in weights.items() if v >= 0.7}

        strengths = []
        weaknesses = []

        for metric, weight in sorted(important.items(), key=lambda x: -x[1]):
            pct = percentiles.get(metric, 50.0)
            label = metric.replace("_", " ").title()
            if pct >= 75:
                strengths.append(f"{label} ({pct:.0f}th percentile)")
            elif pct < 40:
                weaknesses.append(f"{label} ({pct:.0f}th percentile)")

        return strengths[:5], weaknesses[:5]

    def _generate_recommendation(
        self, score: float, strengths: List[str], weaknesses: List[str]
    ) -> str:
        if score >= 85:
            return "Strong signing candidate. Metrics align well with tactical system."
        elif score >= 70:
            if weaknesses:
                areas = ", ".join(w.split(" (")[0] for w in weaknesses[:2])
                return f"Viable signing with coaching focus needed on: {areas}."
            return "Solid fit for rotation and squad depth."
        elif score >= 55:
            return "Below threshold. Consider only if no better alternatives available."
        else:
            return "Not recommended. Significant tactical misalignment."


# ============================================================================
# DEMO
# ============================================================================

if __name__ == "__main__":
    calculator = StyleFitCalculator(TacticalStyle.GEGENPRESSING)

    player = PlayerMetrics(
        player_id=1001,
        player_name="Target Midfielder",
        position="CM",
        minutes_played=2700,
        total_distance=310.0,
        sprint_distance=850.0,
        high_intensity_distance=520.0,
        top_speed=33.5,
        passes_completed=1450,
        passes_attempted=1680,
        progressive_passes=180,
        vertical_passes=420,
        key_passes=45,
        pressures=280,
        tackles=65,
        interceptions=48,
        avg_defensive_line=62.0,
        xT_generation=12.5,
        pitch_control_added=0.65,
        transition_speed_avg=3.8,
        width_occupation=52.0,
    )

    result = calculator.calculate_score(player)

    print(f"\n{'='*60}")
    print(f"STYLE-FIT REPORT: {result['player_name']}")
    print(f"{'='*60}")
    print(f"Style: {result['style']}")
    print(f"Score: {result['style_fit_score']}/100")
    print(f"Grade: {result['grade']}")
    print(f"\nStrengths:")
    for s in result["strengths"]:
        print(f"  + {s}")
    print(f"\nWeaknesses:")
    for w in result["weaknesses"]:
        print(f"  - {w}")
    print(f"\nRecommendation: {result['recommendation']}")

export interface TacticalAlert {
  severity: "LOW" | "MEDIUM" | "HIGH" | "CRITICAL";
  alert_type: string;
  message: string;
  timestamp: string;
  player_id: number;
  metric: number;
  threshold: number;
  action_code: string;
}

export interface UIPayload {
  alert: TacticalAlert;
  match_id: string;
  ui_action: string;
  priority: number;
  timestamp: number;
}

export interface MatchInfo {
  id: string;
  homeTeam: string;
  awayTeam: string;
  minute: number;
  homeScore: number;
  awayScore: number;
  status: "LIVE" | "HT" | "FT" | "PRE";
}

export interface PlayerPosition {
  playerId: number;
  jerseyNumber: number;
  name: string;
  x: number;
  y: number;
  highlighted: boolean;
  team: "home" | "away";
}

export interface ProcessorStats {
  events_processed: number;
  alerts_generated: number;
  window_events: number;
  directness_ratio: number;
}

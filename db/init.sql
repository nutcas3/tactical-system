CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS teams (
    team_id   INTEGER PRIMARY KEY,
    team_name TEXT NOT NULL,
    short_name TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS matches (
    match_id    TEXT PRIMARY KEY,
    home_team_id INTEGER REFERENCES teams(team_id),
    away_team_id INTEGER REFERENCES teams(team_id),
    match_date   TIMESTAMPTZ NOT NULL,
    competition  TEXT,
    venue        TEXT,
    status       TEXT DEFAULT 'SCHEDULED',
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS players (
    player_id   INTEGER PRIMARY KEY,
    player_name TEXT NOT NULL,
    team_id     INTEGER REFERENCES teams(team_id),
    position    TEXT,
    jersey_number INTEGER,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS match_events (
    event_time    TIMESTAMPTZ NOT NULL,
    match_id      TEXT NOT NULL,
    event_id      INTEGER,
    event_type    TEXT NOT NULL,
    player_id     INTEGER,
    team_id       INTEGER,
    period        INTEGER,
    minute        INTEGER,
    second        INTEGER,
    x_start       DOUBLE PRECISION,
    y_start       DOUBLE PRECISION,
    x_end         DOUBLE PRECISION,
    y_end         DOUBLE PRECISION,
    outcome       INTEGER,
    distance_m    DOUBLE PRECISION,
    angle_deg     DOUBLE PRECISION,
    is_progressive BOOLEAN DEFAULT FALSE,
    is_vertical    BOOLEAN DEFAULT FALSE,
    raw_qualifiers JSONB
);

SELECT create_hypertable('match_events', 'event_time', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_events_match ON match_events (match_id, event_time DESC);
CREATE INDEX IF NOT EXISTS idx_events_type ON match_events (event_type, event_time DESC);
CREATE INDEX IF NOT EXISTS idx_events_player ON match_events (player_id, event_time DESC);

CREATE TABLE IF NOT EXISTS tactical_alerts (
    alert_time  TIMESTAMPTZ NOT NULL,
    match_id    TEXT NOT NULL,
    severity    TEXT NOT NULL,
    alert_type  TEXT NOT NULL,
    message     TEXT,
    player_id   INTEGER,
    team_id     INTEGER,
    metric      DOUBLE PRECISION,
    threshold   DOUBLE PRECISION,
    action_code TEXT,
    acknowledged BOOLEAN DEFAULT FALSE
);

SELECT create_hypertable('tactical_alerts', 'alert_time', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_alerts_match ON tactical_alerts (match_id, alert_time DESC);
CREATE INDEX IF NOT EXISTS idx_alerts_severity ON tactical_alerts (severity, alert_time DESC);

CREATE TABLE IF NOT EXISTS style_fit_scores (
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    player_id     INTEGER NOT NULL,
    player_name   TEXT,
    style_name    TEXT NOT NULL,
    score         DOUBLE PRECISION NOT NULL,
    grade         TEXT,
    strengths     JSONB,
    weaknesses    JSONB,
    percentiles   JSONB,
    recommendation TEXT
);

CREATE INDEX IF NOT EXISTS idx_stylefit_player ON style_fit_scores (player_id, calculated_at DESC);
CREATE INDEX IF NOT EXISTS idx_stylefit_score ON style_fit_scores (style_name, score DESC);

CREATE MATERIALIZED VIEW IF NOT EXISTS event_counts_per_minute
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 minute', event_time) AS bucket,
    match_id,
    event_type,
    COUNT(*) AS event_count,
    COUNT(*) FILTER (WHERE is_progressive) AS progressive_count,
    COUNT(*) FILTER (WHERE is_vertical) AS vertical_count
FROM match_events
GROUP BY bucket, match_id, event_type
WITH NO DATA;

SELECT add_continuous_aggregate_policy('event_counts_per_minute',
    start_offset => INTERVAL '1 hour',
    end_offset   => INTERVAL '1 minute',
    schedule_interval => INTERVAL '30 seconds',
    if_not_exists => TRUE
);

CREATE MATERIALIZED VIEW IF NOT EXISTS alert_summary_per_match
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('5 minutes', alert_time) AS bucket,
    match_id,
    severity,
    alert_type,
    COUNT(*) AS alert_count
FROM tactical_alerts
GROUP BY bucket, match_id, severity, alert_type
WITH NO DATA;

SELECT add_continuous_aggregate_policy('alert_summary_per_match',
    start_offset => INTERVAL '1 hour',
    end_offset   => INTERVAL '1 minute',
    schedule_interval => INTERVAL '1 minute',
    if_not_exists => TRUE
);

SELECT add_retention_policy('match_events', INTERVAL '90 days', if_not_exists => TRUE);
SELECT add_retention_policy('tactical_alerts', INTERVAL '90 days', if_not_exists => TRUE);

CREATE OR REPLACE VIEW v_pressing_breakdowns AS
SELECT
    ta.alert_time,
    m.match_id,
    t.team_name,
    ta.message,
    ta.metric AS actual_height,
    ta.threshold AS target_height
FROM tactical_alerts ta
JOIN matches m ON ta.match_id = m.match_id
JOIN teams t ON ta.team_id = t.team_id
WHERE ta.alert_type = 'PRESSING_BREAKDOWN'
ORDER BY ta.alert_time DESC;

CREATE OR REPLACE VIEW v_directness_trend AS
SELECT
    time_bucket('5 minutes', event_time) AS period,
    match_id,
    COUNT(*) FILTER (WHERE event_type = 'PASS') AS total_passes,
    COUNT(*) FILTER (WHERE event_type = 'PASS' AND is_vertical) AS vertical_passes,
    CASE
        WHEN COUNT(*) FILTER (WHERE event_type = 'PASS') > 0
        THEN ROUND(
            COUNT(*) FILTER (WHERE event_type = 'PASS' AND is_vertical)::numeric /
            COUNT(*) FILTER (WHERE event_type = 'PASS')::numeric * 100, 1
        )
        ELSE 0
    END AS directness_pct
FROM match_events
GROUP BY period, match_id
ORDER BY period;

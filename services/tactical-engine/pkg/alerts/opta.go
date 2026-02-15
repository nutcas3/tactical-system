package alerts

import (
	"encoding/xml"
	"fmt"
	"time"
)

// ============================================================================
// OPTA F24 DATA STRUCTURES (Direct from Stats Perform spec)
// ============================================================================

type OptaF24Feed struct {
	XMLName xml.Name   `xml:"Games"`
	Games   []OptaGame `xml:"Game"`
}

type OptaGame struct {
	ID         string      `xml:"id,attr"`
	HomeTeamID string      `xml:"home_team_id,attr"`
	AwayTeamID string      `xml:"away_team_id,attr"`
	Events     []OptaEvent `xml:"Event"`
}

type OptaEvent struct {
	ID         int              `xml:"id,attr"          json:"id"`
	EventID    int              `xml:"event_id,attr"    json:"event_id"`
	TypeID     int              `xml:"type_id,attr"     json:"type_id"`
	Period     int              `xml:"period_id,attr"   json:"period"`
	Min        int              `xml:"min,attr"         json:"min"`
	Sec        int              `xml:"sec,attr"         json:"sec"`
	PlayerID   int              `xml:"player_id,attr"   json:"player_id"`
	TeamID     int              `xml:"team_id,attr"     json:"team_id"`
	Outcome    int              `xml:"outcome,attr"     json:"outcome"`
	X          float64          `xml:"x,attr"           json:"x"`
	Y          float64          `xml:"y,attr"           json:"y"`
	Timestamp  string           `xml:"timestamp,attr"   json:"timestamp"`
	Qualifiers []OptaQualifier  `xml:"Q"                json:"qualifiers"`
}

type OptaQualifier struct {
	ID    int    `xml:"qualifier_id,attr" json:"qualifier_id"`
	Value string `xml:"value,attr"        json:"value"`
}

// ============================================================================
// OPTA DECODING UTILITIES
// ============================================================================

// DecodeOptaEventType maps Opta F24 type IDs to human-readable names
func DecodeOptaEventType(typeID int) string {
	eventMap := map[int]string{
		1:  "PASS",
		2:  "OFFSIDE_PASS",
		3:  "TAKE_ON",
		4:  "FOUL",
		5:  "OUT",
		6:  "CORNER_AWARDED",
		7:  "TACKLE",
		8:  "INTERCEPTION",
		9:  "TURNOVER",
		10: "SAVE",
		11: "CLAIM",
		12: "CLEARANCE",
		13: "SHOT_MISS",
		14: "SHOT_POST",
		15: "SHOT_SAVED",
		16: "GOAL",
		17: "CARD",
		27: "PLAYER_OFF",
		28: "PLAYER_ON",
		30: "END",
		32: "START",
		34: "TEAM_SET_PIECE",
		35: "GOAL_KICK",
		36: "FREE_KICK",
		37: "THROW_IN",
		38: "OFFSIDE_PROVOKED",
		39: "SHIELD_BALL_OPP",
		40: "BALL_TOUCH",
		41: "TEMP_SAVE",
		42: "RESUME",
		43: "CONTENTIOUS_REFEREE",
		44: "POSSESSION_LOSS",
		45: "TACKLE_EFFECTIVE",
		49: "BALL_RECOVERY",
		50: "DISPOSSESSED",
		51: "ERROR",
		52: "TACKLE_LAST_MAN",
		53: "OFFSIDE_PASS_2",
		54: "ATTEMPT_SAVED",
		55: "FOUL_THROW_IN",
		56: "PENALTY_FACED",
		57: "KEEPER_PICK_UP",
		58: "CROSS_NOT_CLAIMED",
		59: "KEEPER_SWEEPER",
		60: "CHANCE_MISSED",
		61: "FORMATION_CHANGE",
		63: "PUNCH",
		64: "GOOD_SKILL",
		65: "DELETED_EVENT",
		66: "AERIAL_LOST",
		67: "CHALLENGE_LOST",
		68: "BLOCKED_PASS",
		69: "DELAYED_START",
		70: "TACKLE_UNCHALLENGED",
		71: "BALL_RECOVERY_2",
		72: "BLOCKED_SHOT",
		73: "OFFSIDE",
		74: "SUBST_ON",
		75: "SUBST_OFF",
		76: "SHIELD_BALL",
		77: "BALL_TOUCH_2",
	}

	if name, exists := eventMap[typeID]; exists {
		return name
	}
	return "UNKNOWN"
}

// ExtractPassDestination reads end coordinates from Opta qualifiers
func ExtractPassDestination(qualifiers []OptaQualifier) (float64, float64) {
	var endX, endY float64

	for _, q := range qualifiers {
		switch q.ID {
		case 140: // Pass end X (0-100 scale)
			fmt.Sscanf(q.Value, "%f", &endX)
		case 141: // Pass end Y (0-100 scale)
			fmt.Sscanf(q.Value, "%f", &endY)
		}
	}

	// Convert to meters (105m x 68m pitch)
	return endX * 1.05, endY * 0.68
}

// ParseOptaTimestamp parses Opta's ISO 8601 timestamp format
func ParseOptaTimestamp(timestamp string) time.Time {
	if timestamp == "" {
		return time.Now()
	}

	// Try RFC3339 first (2024-02-15T20:45:32.123Z)
	t, err := time.Parse(time.RFC3339, timestamp)
	if err == nil {
		return t
	}

	// Try RFC3339Nano
	t, err = time.Parse(time.RFC3339Nano, timestamp)
	if err == nil {
		return t
	}

	// Fallback: Opta sometimes uses "2024-02-15T20:45:32"
	t, err = time.Parse("2006-01-02T15:04:05", timestamp)
	if err == nil {
		return t
	}

	return time.Now()
}

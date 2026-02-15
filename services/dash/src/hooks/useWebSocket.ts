import { useEffect, useRef, useState, useCallback } from "react";
import type { UIPayload } from "../types";

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || "ws://localhost:8080";

interface UseWebSocketReturn {
  alerts: UIPayload[];
  activeAlert: UIPayload | null;
  connected: boolean;
  highlightedPlayers: Set<number>;
  systemAdherence: number;
}

export function useWebSocket(matchId: string): UseWebSocketReturn {
  const [alerts, setAlerts] = useState<UIPayload[]>([]);
  const [activeAlert, setActiveAlert] = useState<UIPayload | null>(null);
  const [connected, setConnected] = useState(false);
  const [highlightedPlayers, setHighlightedPlayers] = useState<Set<number>>(
    new Set()
  );
  const [systemAdherence, setSystemAdherence] = useState(85);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeout = useRef<NodeJS.Timeout | null>(null);

  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return;

    try {
      const ws = new WebSocket(`${WS_URL}/match/${matchId}/alerts`);

      ws.onopen = () => {
        setConnected(true);
        console.log("Connected to tactical engine");
      };

      ws.onmessage = (event) => {
        const payload: UIPayload = JSON.parse(event.data);

        setAlerts((prev) => [payload, ...prev].slice(0, 50));
        setActiveAlert(payload);

        // Execute UI action
        handleUIAction(payload);

        // Auto-dismiss active alert after 10s
        setTimeout(() => {
          setActiveAlert((current) =>
            current?.timestamp === payload.timestamp ? null : current
          );
        }, 10000);
      };

      ws.onclose = () => {
        setConnected(false);
        // Reconnect after 3 seconds
        reconnectTimeout.current = setTimeout(connect, 3000);
      };

      ws.onerror = () => {
        ws.close();
      };

      wsRef.current = ws;
    } catch {
      reconnectTimeout.current = setTimeout(connect, 3000);
    }
  }, [matchId]);

  const handleUIAction = useCallback((payload: UIPayload) => {
    const { ui_action, alert } = payload;

    switch (ui_action) {
      case "PitchMap.highlightPlayer":
        setHighlightedPlayers((prev) => new Set(prev).add(alert.player_id));
        setTimeout(() => {
          setHighlightedPlayers((prev) => {
            const next = new Set(prev);
            next.delete(alert.player_id);
            return next;
          });
        }, 8000);
        break;

      case "Dashboard.showTacticalModal":
        break;

      case "BenchView.flashTimeoutButton":
        break;
    }

    if (alert.alert_type === "SYSTEM_DRIFT") {
      const adherence = Math.max(
        0,
        Math.min(100, Math.round(alert.metric))
      );
      setSystemAdherence(adherence);
    }
  }, []);

  useEffect(() => {
    connect();
    return () => {
      wsRef.current?.close();
      if (reconnectTimeout.current) clearTimeout(reconnectTimeout.current);
    };
  }, [connect]);

  return { alerts, activeAlert, connected, highlightedPlayers, systemAdherence };
}

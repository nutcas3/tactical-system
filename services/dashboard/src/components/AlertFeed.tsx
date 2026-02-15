import { Users, TrendingUp, Activity, AlertCircle, Zap } from "lucide-react";
import type { UIPayload } from "../types";

interface AlertFeedProps {
  alerts: UIPayload[];
}

const SEVERITY_STYLES: Record<string, string> = {
  LOW: "border-blue-500/60 bg-blue-950/30",
  MEDIUM: "border-yellow-500/60 bg-yellow-950/30",
  HIGH: "border-orange-500/60 bg-orange-950/30",
  CRITICAL: "border-red-600/80 bg-red-950/40",
};

const SEVERITY_DOT: Record<string, string> = {
  LOW: "bg-blue-400",
  MEDIUM: "bg-yellow-400",
  HIGH: "bg-orange-400",
  CRITICAL: "bg-red-500 animate-pulse",
};

function getAlertIcon(alertType: string) {
  switch (alertType) {
    case "PRESSING_BREAKDOWN":
      return <Users className="w-4 h-4 text-orange-400" />;
    case "VERTICALITY_DROP":
      return <TrendingUp className="w-4 h-4 text-yellow-400" />;
    case "SYSTEM_DRIFT":
      return <Activity className="w-4 h-4 text-red-400" />;
    case "GOAL_EVENT":
      return <Zap className="w-4 h-4 text-green-400" />;
    default:
      return <AlertCircle className="w-4 h-4 text-gray-400" />;
  }
}

function formatTime(timestamp: number): string {
  return new Date(timestamp * 1000).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

export default function AlertFeed({ alerts }: AlertFeedProps) {
  return (
    <div className="bg-gray-900 rounded-xl p-5 border border-gray-800 flex flex-col h-full">
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-lg font-semibold text-gray-200">Alert Timeline</h2>
        <span className="text-xs text-gray-500 font-mono">
          {alerts.length} alerts
        </span>
      </div>

      <div className="space-y-2.5 overflow-y-auto flex-1 max-h-[680px] pr-1 scrollbar-thin">
        {alerts.length === 0 && (
          <div className="text-center text-gray-600 py-12 text-sm">
            No alerts yet. Waiting for match events...
          </div>
        )}

        {alerts.map((payload, idx) => (
          <div
            key={`${payload.timestamp}-${idx}`}
            className={`rounded-lg p-3 text-sm border-l-4 transition-all ${
              SEVERITY_STYLES[payload.alert.severity] || "border-gray-600 bg-gray-800"
            } ${idx === 0 ? "animate-slide-in" : ""}`}
          >
            <div className="flex items-center justify-between mb-1.5">
              <div className="flex items-center gap-2">
                <span
                  className={`w-2 h-2 rounded-full ${
                    SEVERITY_DOT[payload.alert.severity] || "bg-gray-500"
                  }`}
                />
                {getAlertIcon(payload.alert.alert_type)}
                <span className="font-semibold text-xs uppercase tracking-wider text-gray-300">
                  {payload.alert.alert_type.replace(/_/g, " ")}
                </span>
              </div>
              <span className="text-[10px] text-gray-500 font-mono">
                {formatTime(payload.timestamp)}
              </span>
            </div>

            <p className="text-gray-300 leading-snug text-[13px]">
              {payload.alert.message}
            </p>

            {payload.alert.metric !== 0 && (
              <div className="flex gap-4 mt-2 text-[11px] text-gray-500">
                <span>
                  Actual:{" "}
                  <span className="font-mono text-gray-400">
                    {payload.alert.metric.toFixed(1)}
                  </span>
                </span>
                {payload.alert.threshold !== 0 && (
                  <span>
                    Target:{" "}
                    <span className="font-mono text-gray-400">
                      {payload.alert.threshold.toFixed(1)}
                    </span>
                  </span>
                )}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}

import { Users, TrendingUp, Activity, AlertCircle } from "lucide-react";
import type { UIPayload } from "../types";

interface ActiveAlertBannerProps {
  payload: UIPayload;
}

const SEVERITY_BG: Record<string, string> = {
  LOW: "bg-blue-600/80",
  MEDIUM: "bg-yellow-600/80",
  HIGH: "bg-orange-600/80",
  CRITICAL: "bg-red-700/90 animate-critical-flash",
};

function getIcon(alertType: string) {
  switch (alertType) {
    case "PRESSING_BREAKDOWN":
      return <Users className="w-6 h-6" />;
    case "VERTICALITY_DROP":
      return <TrendingUp className="w-6 h-6" />;
    case "SYSTEM_DRIFT":
      return <Activity className="w-6 h-6" />;
    default:
      return <AlertCircle className="w-6 h-6" />;
  }
}

export default function ActiveAlertBanner({ payload }: ActiveAlertBannerProps) {
  const { alert } = payload;

  return (
    <div
      className={`${
        SEVERITY_BG[alert.severity] || "bg-gray-700"
      } rounded-xl p-5 shadow-2xl animate-pulse-subtle`}
    >
      <div className="flex items-start gap-4">
        <div className="mt-0.5 shrink-0">{getIcon(alert.alert_type)}</div>
        <div className="flex-1 min-w-0">
          <div className="text-xs font-bold uppercase tracking-widest mb-1 opacity-80">
            {alert.severity} ALERT
          </div>
          <div className="text-lg font-medium leading-snug mb-2">
            {alert.message}
          </div>
          <div className="flex gap-6 text-sm opacity-75">
            {alert.metric !== 0 && (
              <div>
                Metric:{" "}
                <span className="font-mono font-semibold">
                  {alert.metric.toFixed(1)}
                </span>
              </div>
            )}
            {alert.threshold !== 0 && (
              <div>
                Target:{" "}
                <span className="font-mono font-semibold">
                  {alert.threshold.toFixed(1)}
                </span>
              </div>
            )}
            {alert.player_id !== 0 && (
              <div>
                Player:{" "}
                <span className="font-mono font-semibold">
                  #{alert.player_id}
                </span>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

import { useWebSocket } from "./hooks/useWebSocket";
import PitchMap from "./components/PitchMap";
import AlertFeed from "./components/AlertFeed";
import TacticalGauge from "./components/TacticalGauge";
import ActiveAlertBanner from "./components/ActiveAlertBanner";
import ConnectionStatus from "./components/ConnectionStatus";
import { Shield } from "lucide-react";

const MATCH_ID = "match_12345";

function App() {
  const { alerts, activeAlert, connected, highlightedPlayers, systemAdherence } =
    useWebSocket(MATCH_ID);

  return (
    <div className="min-h-screen bg-gray-950 text-white">
      <header className="border-b border-gray-800 bg-gray-950/80 backdrop-blur-sm sticky top-0 z-50">
        <div className="max-w-[1600px] mx-auto px-6 py-4 flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Shield className="w-7 h-7 text-emerald-500" />
            <div>
              <h1 className="text-xl font-bold tracking-tight">
                Tactical Intelligence
              </h1>
              <p className="text-xs text-gray-500">
                Liverpool FC vs Manchester United · Live · 67'
              </p>
            </div>
          </div>

          <div className="flex items-center gap-6">
            <ConnectionStatus connected={connected} />
            <div className="text-right">
              <div className="text-[10px] text-gray-500 uppercase tracking-widest">
                System Adherence
              </div>
              <div
                className={`text-2xl font-bold tabular-nums ${
                  systemAdherence >= 70 ? "text-green-400" : "text-red-400"
                }`}
              >
                {systemAdherence}%
              </div>
            </div>
          </div>
        </div>
      </header>

      <main className="max-w-[1600px] mx-auto px-6 py-6">
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-6">
            {activeAlert && <ActiveAlertBanner payload={activeAlert} />}

            <PitchMap highlightedPlayers={highlightedPlayers} />

            <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
              <h2 className="text-lg font-semibold mb-5 text-gray-200">
                Tactical Metrics
              </h2>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-6">
                <TacticalGauge
                  value={systemAdherence}
                  label="System Adherence"
                  sublabel="Gegenpressing"
                />
                <TacticalGauge
                  value={72}
                  label="Pressing Height"
                  sublabel="Target: 65m"
                />
                <TacticalGauge
                  value={58}
                  label="Verticality"
                  sublabel="Target: 65%"
                />
                <TacticalGauge
                  value={81}
                  label="Width Usage"
                  sublabel="Target: 68m"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
              {[
                { label: "Events Processed", value: alerts.length * 47, unit: "" },
                { label: "Alerts Generated", value: alerts.length, unit: "" },
                { label: "Avg Latency", value: 12, unit: "ms" },
                { label: "WS Clients", value: connected ? 1 : 0, unit: "" },
              ].map((stat) => (
                <div
                  key={stat.label}
                  className="bg-gray-900 rounded-lg p-4 border border-gray-800"
                >
                  <div className="text-[10px] text-gray-500 uppercase tracking-widest mb-1">
                    {stat.label}
                  </div>
                  <div className="text-xl font-bold tabular-nums text-gray-200">
                    {stat.value.toLocaleString()}
                    {stat.unit && (
                      <span className="text-xs text-gray-500 ml-1">
                        {stat.unit}
                      </span>
                    )}
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="lg:col-span-1">
            <AlertFeed alerts={alerts} />
          </div>
        </div>
      </main>
    </div>
  );
}

export default App

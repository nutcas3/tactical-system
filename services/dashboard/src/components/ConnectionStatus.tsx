import { Wifi, WifiOff } from "lucide-react";

interface ConnectionStatusProps {
  connected: boolean;
}

export default function ConnectionStatus({ connected }: ConnectionStatusProps) {
  return (
    <div
      className={`flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-medium ${
        connected
          ? "bg-green-950/50 text-green-400 border border-green-800/50"
          : "bg-red-950/50 text-red-400 border border-red-800/50 animate-pulse"
      }`}
    >
      {connected ? (
        <Wifi className="w-3 h-3" />
      ) : (
        <WifiOff className="w-3 h-3" />
      )}
      {connected ? "Live" : "Disconnected"}
    </div>
  );
}

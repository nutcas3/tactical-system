
interface TacticalGaugeProps {
  value: number;
  label: string;
  sublabel?: string;
}

export default function TacticalGauge({ value, label, sublabel }: TacticalGaugeProps) {
  const clamped = Math.max(0, Math.min(100, value));
  const radius = 58;
  const stroke = 10;
  const circumference = 2 * Math.PI * radius;
  const offset = circumference - (clamped / 100) * circumference;

  const color =
    clamped >= 80
      ? "#22c55e"
      : clamped >= 60
      ? "#eab308"
      : clamped >= 40
      ? "#f97316"
      : "#ef4444";

  const bgColor =
    clamped >= 80
      ? "text-green-400"
      : clamped >= 60
      ? "text-yellow-400"
      : clamped >= 40
      ? "text-orange-400"
      : "text-red-400";

  return (
    <div className="flex flex-col items-center">
      <div className="relative w-36 h-36">
        <svg className="w-full h-full -rotate-90" viewBox="0 0 140 140">
          {/* Background ring */}
          <circle
            cx="70"
            cy="70"
            r={radius}
            fill="none"
            stroke="rgba(255,255,255,0.06)"
            strokeWidth={stroke}
          />
          {/* Value ring */}
          <circle
            cx="70"
            cy="70"
            r={radius}
            fill="none"
            stroke={color}
            strokeWidth={stroke}
            strokeLinecap="round"
            strokeDasharray={circumference}
            strokeDashoffset={offset}
            className="transition-all duration-700 ease-out"
          />
        </svg>
        <div className="absolute inset-0 flex flex-col items-center justify-center">
          <span className={`text-3xl font-bold tabular-nums ${bgColor}`}>
            {clamped}
          </span>
          <span className="text-[10px] text-gray-500 uppercase tracking-widest">
            / 100
          </span>
        </div>
      </div>
      <div className="mt-2 text-center">
        <div className="text-sm font-medium text-gray-300">{label}</div>
        {sublabel && (
          <div className="text-[11px] text-gray-500">{sublabel}</div>
        )}
      </div>
    </div>
  );
}

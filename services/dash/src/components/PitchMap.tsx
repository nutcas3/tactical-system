import { useEffect, useRef } from "react";

interface PitchMapProps {
  highlightedPlayers: Set<number>;
  width?: number;
  height?: number;
}

const PITCH_PAD = 40;

export default function PitchMap({
  highlightedPlayers,
  width = 800,
  height = 520,
}: PitchMapProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;
    canvas.width = width * dpr;
    canvas.height = height * dpr;
    ctx.scale(dpr, dpr);

    ctx.clearRect(0, 0, width, height);

    // Pitch background
    ctx.fillStyle = "#0f4d1a";
    ctx.fillRect(PITCH_PAD, PITCH_PAD, width - PITCH_PAD * 2, height - PITCH_PAD * 2);

    drawPitch(ctx, width, height);
    drawHighlightedPlayers(ctx, width, height, highlightedPlayers);
  }, [highlightedPlayers, width, height]);

  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
      <h2 className="text-lg font-semibold mb-4 text-gray-200">Live Pitch Map</h2>
      <canvas
        ref={canvasRef}
        style={{ width, height }}
        className="w-full rounded-lg border border-green-900/40"
      />
      {highlightedPlayers.size > 0 && (
        <div className="mt-3 flex gap-2 flex-wrap">
          {Array.from(highlightedPlayers).map((id) => (
            <span
              key={id}
              className="px-2 py-1 bg-red-600/20 text-red-400 text-xs rounded-full border border-red-600/30 font-mono"
            >
              #{id} flagged
            </span>
          ))}
        </div>
      )}
    </div>
  );
}

function drawPitch(ctx: CanvasRenderingContext2D, w: number, h: number) {
  const pw = w - PITCH_PAD * 2;
  const ph = h - PITCH_PAD * 2;
  const left = PITCH_PAD;
  const top = PITCH_PAD;

  ctx.strokeStyle = "rgba(255,255,255,0.5)";
  ctx.lineWidth = 1.5;

  ctx.strokeRect(left, top, pw, ph);

  ctx.beginPath();
  ctx.moveTo(left + pw / 2, top);
  ctx.lineTo(left + pw / 2, top + ph);
  ctx.stroke();

  ctx.beginPath();
  ctx.arc(left + pw / 2, top + ph / 2, ph * 0.12, 0, Math.PI * 2);
  ctx.stroke();

  ctx.fillStyle = "rgba(255,255,255,0.5)";
  ctx.beginPath();
  ctx.arc(left + pw / 2, top + ph / 2, 3, 0, Math.PI * 2);
  ctx.fill();

  const paW = pw * 0.16;
  const paH = ph * 0.44;
  ctx.strokeRect(left, top + (ph - paH) / 2, paW, paH);

  ctx.strokeRect(left + pw - paW, top + (ph - paH) / 2, paW, paH);

  const gaW = pw * 0.055;
  const gaH = ph * 0.2;
  ctx.strokeRect(left, top + (ph - gaH) / 2, gaW, gaH);

  ctx.strokeRect(left + pw - gaW, top + (ph - gaH) / 2, gaW, gaH);

  ctx.fillStyle = "rgba(255,255,255,0.5)";
  ctx.beginPath();
  ctx.arc(left + pw * 0.11, top + ph / 2, 3, 0, Math.PI * 2);
  ctx.fill();
  ctx.beginPath();
  ctx.arc(left + pw * 0.89, top + ph / 2, 3, 0, Math.PI * 2);
  ctx.fill();

  const cornerR = pw * 0.015;
  [
    [left, top, 0, Math.PI / 2],
    [left + pw, top, Math.PI / 2, Math.PI],
    [left, top + ph, -Math.PI / 2, 0],
    [left + pw, top + ph, Math.PI, 3 * Math.PI / 2],
  ].forEach(([cx, cy, start, end]) => {
    ctx.beginPath();
    ctx.arc(cx as number, cy as number, cornerR, start as number, end as number);
    ctx.stroke();
  });

  ctx.fillStyle = "rgba(255,255,255,0.015)";
  const stripeCount = 12;
  const stripeW = pw / stripeCount;
  for (let i = 0; i < stripeCount; i += 2) {
    ctx.fillRect(left + i * stripeW, top, stripeW, ph);
  }
}

function drawHighlightedPlayers(
  ctx: CanvasRenderingContext2D,
  w: number,
  h: number,
  players: Set<number>
) {
  const pw = w - PITCH_PAD * 2;
  const ph = h - PITCH_PAD * 2;

  players.forEach((playerId) => {
    const seed = playerId * 2654435761;
    const px = ((seed >>> 0) % 800) / 1000;
    const py = ((seed * 7 >>> 0) % 800) / 1000;

    const x = PITCH_PAD + 0.1 * pw + px * 0.8 * pw;
    const y = PITCH_PAD + 0.1 * ph + py * 0.8 * ph;

    const gradient = ctx.createRadialGradient(x, y, 0, x, y, 30);
    gradient.addColorStop(0, "rgba(239, 68, 68, 0.4)");
    gradient.addColorStop(1, "rgba(239, 68, 68, 0)");
    ctx.fillStyle = gradient;
    ctx.beginPath();
    ctx.arc(x, y, 30, 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = "#ef4444";
    ctx.beginPath();
    ctx.arc(x, y, 12, 0, Math.PI * 2);
    ctx.fill();

    ctx.strokeStyle = "#fca5a5";
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(x, y, 12, 0, Math.PI * 2);
    ctx.stroke();

    ctx.fillStyle = "white";
    ctx.font = "bold 10px monospace";
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.fillText(`#${playerId}`, x, y);
  });
}

# Tactical Intelligence Dashboard

Modern React dashboard with 3D pitch visualization for real-time tactical analysis.

## Tech Stack

- **React 18** - UI library
- **Vite 8** - Build tool with instant HMR
- **TailwindCSS v4** - Utility-first CSS (10x faster builds)
- **TanStack Query** - Data fetching and caching
- **Three.js** - 3D pitch visualization
- **Lucide React** - Modern icon library
- **Zustand** - State management
- **TypeScript** - Type safety

## Quick Start

### Using Bun (Recommended)

```bash
# Install dependencies
bun install

# Start development server
bun run dev

# Build for production
bun run build
```

### Using npm

```bash
npm install
npm run dev
```

Visit http://localhost:3000

## Features

### 2D Pitch Map
Canvas-based 2D pitch with player highlighting and tactical overlays

### 3D Pitch View
Interactive Three.js 3D pitch with:
- Orbit controls (rotate, zoom, pan)
- Player markers with glow effects
- Realistic pitch markings and goals
- Grid overlay for spatial reference

### Real-Time Alerts
WebSocket connection to tactical engine for live alerts:
- Pressing breakdowns
- Verticality drops
- System drift warnings
- Player-specific alerts

### Tactical Metrics
Live gauges showing:
- System adherence
- Pressing height
- Verticality
- Width usage

## Project Structure

```
services/dash/
├── src/
│   ├── components/
│   │   ├── pitch3d/              # 3D pitch components
│   │   │   ├── index.tsx         # Main Pitch3D component
│   │   │   ├── PitchSurface.tsx  # Pitch surface
│   │   │   ├── PitchLines.tsx    # Pitch markings
│   │   │   ├── Goal.tsx          # Goal structures
│   │   │   └── PlayerMarkers.tsx # Player visualization
│   │   ├── PitchMap.tsx          # 2D canvas pitch
│   │   ├── AlertFeed.tsx         # Real-time alerts
│   │   ├── TacticalGauge.tsx     # Circular metrics
│   │   ├── ActiveAlertBanner.tsx # Alert banner
│   │   └── ConnectionStatus.tsx  # WebSocket status
│   ├── hooks/
│   │   └── useWebSocket.ts       # WebSocket hook
│   ├── types/
│   │   └── index.ts              # TypeScript types
│   ├── App.tsx                   # Main dashboard
│   ├── main.tsx                  # Entry point
│   └── index.css                 # TailwindCSS v4
├── package.json
├── vite.config.ts
└── tsconfig.json
```

## Environment Variables

Create `.env` file:

```bash
VITE_WS_URL=ws://localhost:8080
VITE_API_URL=http://localhost:8000
```

## Development

### Hot Module Replacement
Vite provides instant HMR - changes reflect in ~50ms

### TailwindCSS v4
New `@import "tailwindcss"` syntax with 10x faster builds

### React Compiler
Enabled for automatic optimization

## 3D Pitch Controls

- **Left Mouse**: Rotate camera
- **Right Mouse**: Pan view
- **Scroll**: Zoom in/out
- **Touch**: Full mobile support

## WebSocket Integration

Connects to tactical engine at `ws://localhost:8080/match/{matchId}/alerts`

Receives real-time alerts with:
- Alert type and severity
- Player IDs
- Tactical metrics
- UI actions

## Building for Production

```bash
bun run build
```

Output in `dist/` folder, optimized and minified.

## Docker

```bash
docker build -t tactical-dash .
docker run -p 3000:3000 tactical-dash
```

## Performance

- **Dev server start**: ~500ms
- **HMR**: ~50ms
- **Production build**: ~5s
- **Bundle size**: ~200KB (gzipped)

## Browser Support

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+

## License

MIT License

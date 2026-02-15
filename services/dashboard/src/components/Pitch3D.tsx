import { Canvas } from '@react-three/fiber'
import { OrbitControls, Grid } from '@react-three/drei'
import { PitchSurface } from './pitch3d/PitchSurface'
import { PitchLines } from './pitch3d/PitchLines'
import { Goal } from './pitch3d/Goal'
import { PlayerMarkers } from './pitch3d/PlayerMarkers'

interface Pitch3DProps {
  highlightedPlayers: Set<number>
  width?: number
  height?: number
}

export default function Pitch3D({ highlightedPlayers, width = 800, height = 600 }: Pitch3DProps) {
  return (
    <div className="bg-gray-900 rounded-xl p-6 border border-gray-800">
      <h2 className="text-lg font-semibold mb-4 text-gray-200">3D Pitch View</h2>
      <div style={{ width, height }} className="rounded-lg overflow-hidden border border-green-900/40">
        <Canvas camera={{ position: [0, 50, 80], fov: 50 }}>
          <ambientLight intensity={0.5} />
          <directionalLight position={[10, 20, 10]} intensity={1} castShadow />
          <pointLight position={[-10, 10, -10]} intensity={0.5} />
          
          <group>
            <PitchSurface />
            <PitchLines />
            <Goal position={[52.5, 0, 0]} />
            <Goal position={[-52.5, 0, 0]} rotation={[0, Math.PI, 0]} />
          </group>
          
          <PlayerMarkers players={highlightedPlayers} />
          
          <OrbitControls 
            enablePan={true}
            enableZoom={true}
            enableRotate={true}
            minDistance={30}
            maxDistance={150}
            maxPolarAngle={Math.PI / 2.2}
          />
          
          <Grid
            args={[105, 68]}
            cellSize={5}
            cellThickness={0.5}
            cellColor="#1a4d2e"
            sectionSize={10}
            sectionThickness={1}
            sectionColor="#2d6a4f"
            fadeDistance={200}
            fadeStrength={1}
            position={[0, -0.01, 0]}
          />
        </Canvas>
      </div>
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
  )
}

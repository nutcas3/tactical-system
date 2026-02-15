import { Canvas } from '@react-three/fiber'
import { OrbitControls, Grid, Text } from '@react-three/drei'
import { useMemo } from 'react'
import * as THREE from 'three'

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
          
          <PitchGeometry />
          <HighlightedPlayers players={highlightedPlayers} />
          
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

function PitchGeometry() {
  return (
    <group>
      <mesh rotation={[-Math.PI / 2, 0, 0]} receiveShadow>
        <planeGeometry args={[105, 68]} />
        <meshStandardMaterial color="#0f4d1a" />
      </mesh>

      <PitchLines />
      
      <Goal position={[52.5, 0, 0]} />
      <Goal position={[-52.5, 0, 0]} rotation={[0, Math.PI, 0]} />
    </group>
  )
}

function PitchLines() {
  const lineColor = '#ffffff'
  const lineWidth = 0.12

  return (
    <group position={[0, 0.02, 0]}>
      <Line points={[[-52.5, 0, -34], [52.5, 0, -34]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[-52.5, 0, 34], [52.5, 0, 34]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[-52.5, 0, -34], [-52.5, 0, 34]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[52.5, 0, -34], [52.5, 0, 34]]} color={lineColor} lineWidth={lineWidth} />

      <Line points={[[0, 0, -34], [0, 0, 34]]} color={lineColor} lineWidth={lineWidth} />

      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, 0, 0]}>
        <ringGeometry args={[9.14, 9.26, 64]} />
        <meshBasicMaterial color={lineColor} />
      </mesh>

      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[0, 0, 0]}>
        <circleGeometry args={[0.2, 32]} />
        <meshBasicMaterial color={lineColor} />
      </mesh>

      <PenaltyArea position={[36, 0, 0]} />
      <PenaltyArea position={[-36, 0, 0]} flip />
    </group>
  )
}

function PenaltyArea({ position, flip = false }: { position: [number, number, number]; flip?: boolean }) {
  const lineColor = '#ffffff'
  const lineWidth = 0.12
  const dir = flip ? -1 : 1

  return (
    <group position={position}>
      <Line points={[[0, 0, -20.16], [0, 0, 20.16]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[0, 0, -20.16], [dir * 16.5, 0, -20.16]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[0, 0, 20.16], [dir * 16.5, 0, 20.16]]} color={lineColor} lineWidth={lineWidth} />

      <Line points={[[0, 0, -9.16], [dir * 5.5, 0, -9.16]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[0, 0, 9.16], [dir * 5.5, 0, 9.16]]} color={lineColor} lineWidth={lineWidth} />
      <Line points={[[dir * 5.5, 0, -9.16], [dir * 5.5, 0, 9.16]]} color={lineColor} lineWidth={lineWidth} />

      <mesh rotation={[-Math.PI / 2, 0, 0]} position={[dir * 11, 0, 0]}>
        <circleGeometry args={[0.2, 32]} />
        <meshBasicMaterial color={lineColor} />
      </mesh>

      <mesh rotation={[-Math.PI / 2, 0, flip ? 0 : Math.PI]} position={[dir * 11, 0, 0]}>
        <ringGeometry args={[9.14, 9.26, 64, 1, Math.PI * 0.6, Math.PI * 0.8]} />
        <meshBasicMaterial color={lineColor} />
      </mesh>
    </group>
  )
}

function Goal({ position, rotation = [0, 0, 0] }: { position: [number, number, number]; rotation?: [number, number, number] }) {
  return (
    <group position={position} rotation={rotation}>
      <mesh position={[0, 1.22, -3.66]}>
        <cylinderGeometry args={[0.06, 0.06, 2.44]} />
        <meshStandardMaterial color="#ffffff" />
      </mesh>
      <mesh position={[0, 1.22, 3.66]}>
        <cylinderGeometry args={[0.06, 0.06, 2.44]} />
        <meshStandardMaterial color="#ffffff" />
      </mesh>
      <mesh position={[0, 2.44, 0]} rotation={[0, 0, Math.PI / 2]}>
        <cylinderGeometry args={[0.06, 0.06, 7.32]} />
        <meshStandardMaterial color="#ffffff" />
      </mesh>
      <mesh position={[-0.5, 1.22, 0]}>
        <boxGeometry args={[1, 2.44, 7.32]} />
        <meshStandardMaterial color="#cccccc" wireframe opacity={0.3} transparent />
      </mesh>
    </group>
  )
}

function Line({ points, color, lineWidth }: { points: [number, number, number][]; color: string; lineWidth: number }) {
  const geometry = useMemo(() => {
    const vertices = new Float32Array(points.flat())
    const geo = new THREE.BufferGeometry()
    geo.setAttribute('position', new THREE.BufferAttribute(vertices, 3))
    return geo
  }, [points])

  return (
    <primitive object={new THREE.Line(geometry, new THREE.LineBasicMaterial({ color, linewidth: lineWidth }))} />
  )
}

function HighlightedPlayers({ players }: { players: Set<number> }) {
  return (
    <group>
      {Array.from(players).map((playerId) => {
        const seed = playerId * 2654435761
        const px = ((seed >>> 0) % 800) / 1000
        const py = ((seed * 7 >>> 0) % 800) / 1000

        const x = -42 + px * 84
        const z = -27.2 + py * 54.4

        return (
          <group key={playerId} position={[x, 0, z]}>
            <mesh position={[0, 2, 0]} castShadow>
              <sphereGeometry args={[0.8, 32, 32]} />
              <meshStandardMaterial color="#ef4444" emissive="#ef4444" emissiveIntensity={0.5} />
            </mesh>
            
            <mesh position={[0, 0.1, 0]}>
              <cylinderGeometry args={[2, 2, 0.1, 32]} />
              <meshBasicMaterial color="#ef4444" transparent opacity={0.3} />
            </mesh>

            <Text
              position={[0, 3, 0]}
              fontSize={0.8}
              color="white"
              anchorX="center"
              anchorY="middle"
            >
              #{playerId}
            </Text>
          </group>
        )
      })}
    </group>
  )
}

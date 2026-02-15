import { useMemo } from 'react'
import * as THREE from 'three'

interface LineProps {
  points: [number, number, number][]
  color: string
  lineWidth: number
}

export function Line({ points, color, lineWidth }: LineProps) {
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

export function PitchLines() {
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

interface PenaltyAreaProps {
  position: [number, number, number]
  flip?: boolean
}

function PenaltyArea({ position, flip = false }: PenaltyAreaProps) {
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

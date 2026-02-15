import { Text } from '@react-three/drei'

interface PlayerMarkersProps {
  players: Set<number>
}

export function PlayerMarkers({ players }: PlayerMarkersProps) {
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

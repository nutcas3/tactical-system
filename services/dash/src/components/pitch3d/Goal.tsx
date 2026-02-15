interface GoalProps {
  position: [number, number, number]
  rotation?: [number, number, number]
}

export function Goal({ position, rotation = [0, 0, 0] }: GoalProps) {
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

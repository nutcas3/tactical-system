export function PitchSurface() {
  return (
    <mesh rotation={[-Math.PI / 2, 0, 0]} receiveShadow>
      <planeGeometry args={[105, 68]} />
      <meshStandardMaterial color="#0f4d1a" />
    </mesh>
  )
}

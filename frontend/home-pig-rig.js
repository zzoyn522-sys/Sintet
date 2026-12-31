// Minecraft's legacy 64x32 pig layout, converted from the vanilla model:
// https://github.com/Mojang/bedrock-samples/blob/main/resource_pack/models/entity/pig_v1.0.geo.json
// Renderer axes: +X right, +Y down (floor Y=0), +Z toward the snout.
export function pigRig({swing=0} = {}) {
  const pieces = [
    [0, -13, -2, -5, -10, -1, 10, 16, 8, 28, 8, -Math.PI / 2],
    // Three units inside the shoulder, one unit lower than the legacy pose.
    // The head and muzzle stay fixed against the trunk during every motion.
    [0, -11, 5, -4, -4, 0, 8, 8, 8, 0, 0],
    [0, -11, 5, -2, 0, 8, 4, 3, 1, 16, 16],
  ];
  for (const x of [-3, 3]) for (const z of [-7, 5]) {
    const diagonal = Math.sign(x * z);
    const angle = Math.max(-.48, Math.min(.48, diagonal * swing));
    // Rotating around the shoulder raises a hoof and can also drive a corner
    // below the floor. Offset the pivot by that corner, then lift only the
    // advancing diagonal; the opposing pair stays at the planted height.
    const lowest = 6 * Math.cos(angle) + 2 * Math.abs(Math.sin(angle));
    const lift = Math.max(0, angle) * 1.7;
    pieces.push([x, -lowest - lift, z, -2, 0, -2, 4, 6, 4, 0, 16, angle]);
  }
  return pieces.map(([x,y,z,...piece]) => [[x,y,z],...piece]);
}

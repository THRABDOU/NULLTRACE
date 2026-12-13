// See THIRD_PARTY_NOTICES.md for the Taste Skill ascii-shade reference.
// Orthographic point surfaces. Depth, illumination and decaying light live
// in character space, independent of screen density and diagnostic data.
const { sin, cos, PI, max, min, floor } = Math;
const ramp = " .,:;+iox%#@";
const ink = [
  "",
  "#104782",
  "#135bb2",
  "#126ee0",
  "#1186ff",
  "#159dff",
  "#20baff",
  "#30ccff",
  "#53deff",
  "#87edff",
  "#c8f9ff",
  "#efffff",
];
const bayer = [0, 2, 3, 1];
export const forms = ["Gyroscope", "Trefoil", "Wave field"];

export function instrument(canvas: HTMLCanvasElement) {
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  const atlas = document.createElement("canvas");
  const brush = atlas.getContext("2d")!;
  let w = 0,
    h = 0,
    cols = 0,
    rows = 0;
  let depth = new Float32Array(),
    light = new Float32Array(),
    memory = new Float32Array(),
    outgoing = new Float32Array(),
    previous = new Uint8Array();
  let time = 0,
    mode = 0,
    elapsed = 1;
  function resize() {
    // Supersample the atlas so small punctuation survives fractional browser zoom.
    w = 8;
    h = 14;
    cols = min(260, max(1, Math.round(canvas.clientWidth / 4)));
    rows = min(72, max(1, Math.round(canvas.clientHeight / 7)));
    canvas.width = w * cols;
    canvas.height = h * rows;
    atlas.width = w * ramp.length;
    atlas.height = h;
    brush.font = "bold " + h + "px monospace";
    brush.textAlign = "center";
    brush.textBaseline = "middle";
    for (let i = 1; i < ramp.length; i++) {
      brush.fillStyle = ink[i];
      brush.fillText(ramp[i], w * (i + 0.5), h * 0.54);
    }
    const size = cols * rows;
    depth = new Float32Array(size);
    light = new Float32Array(size);
    memory = new Float32Array(size);
    outgoing = new Float32Array(size);
    elapsed = 1;
    previous = new Uint8Array(size);
    draw(0);
  }
  function trail(e: PointerEvent) {
    const box = canvas.getBoundingClientRect();
    const x = floor(((e.clientX - box.left) * cols) / box.width),
      y = floor(((e.clientY - box.top) * rows) / box.height);
    for (let dy = -1; dy <= 1; dy++)
      for (let dx = -2; dx <= 2; dx++) {
        const k = (y + dy) * cols + x + dx;
        if (k >= 0 && k < memory.length && x + dx >= 0 && x + dx < cols)
          memory[k] = max(memory[k], 1 - 0.18 * (dx * dx + dy * dy));
      }
  }
  function draw(dt: number) {
    time += dt;
    elapsed += dt;
    depth.fill(-10);
    light.fill(0);
    const scale = min(rows * 0.44, cols * 0.23);
    const a = -0.52 + time * 0.42;
    function point(x: number, y: number, z: number, l: number) {
      const col = floor(cols * 0.5 + x * scale * 1.85),
        row = floor(rows * 0.5 + y * scale);
      const k = row * cols + col;
      if (col >= 0 && col < cols && row >= 0 && row < rows && z > depth[k]) {
        depth[k] = z;
        light[k] = l;
      }
    }
    if (mode !== 2) {
      // Oscilloscope side traces, drawn behind the solid rings.
      for (let i = 0; i < cols; i++) {
        const x = (i - cols / 2 + 0.5) / (scale * 1.85);
        const d = Math.abs(x);
        if (d < 1.14) continue;
        const amplitude = 0.24 * Math.exp(-((d - 1.66) ** 2) * 6);
        for (let k = 0; k < 9; k++) {
          const y =
            amplitude *
            sin(9 * x + time * 1.6 + k * 0.34) *
            cos(2 * x - time * 0.7);
          point(
            x,
            y,
            -2,
            (0.68 - k * 0.052) * min(1, (1 - Math.abs((2 * i) / cols - 1)) * 6),
          );
        }
      }
    }
    if (mode === 2) {
      for (let j = 0; j < 80; j++)
        for (let i = 0; i < cols; i++) {
          const x = (i - cols / 2 + 0.5) / (scale * 1.85),
            z = j / 40 - 1;
          const y =
            0.29 * sin(x * 3 + time * 1.2 + z * 3) +
            0.16 * cos(5 * z - 2 * x + time) +
            0.08 * sin(6 * x + z - time);
          point(
            x,
            y + z * 0.48,
            z,
            (0.54 - y) *
              min(1, (1 - Math.abs((2 * i) / cols - 1)) * 4) *
              (j % 5 ? 0.45 : 1.1),
          );
        }
    } else {
      // Sweep circular sections along three gimbal axes, or along a torus knot.
      const knot = mode === 1;
      for (let band = 0; band < (knot ? 1 : 4); band++) {
        const tilt =
          [0.49, -1.19, 0.57, 0][band] + 0.26 * sin(time * 0.7 + band);
        const axis = a + band * (1.55 + 0.3 * sin(time * 0.5)),
          c = cos(axis),
          s = sin(axis);
        const ct = cos(tilt),
          st = sin(tilt);
        const steps = knot ? 480 : 180;
        for (let i = 0; i < steps; i++) {
          const u = (2 * PI * i) / steps,
            v = knot ? 2 * u + a : u + a * (band + 1);
          const r = knot
            ? 0.58 + 0.29 * cos(3 * u)
            : [0.91, 0.69, 0.47, 0][band];
          const x = r * cos(v),
            y = r * sin(v) * (knot ? 1 : ct),
            z = knot ? 0.34 * sin(3 * u) : r * sin(v) * st;
          const px = knot ? x : x * c - y * s,
            py = knot ? y + z * 0.16 : x * s + y * c;
          const radius = knot ? 0.125 : band === 3 ? 0.26 : 0.081;
          // Sphere splats give rounded surfaces with screen-space normals.
          const rx = radius * scale * 1.85,
            ry = radius * scale;
          for (let j = -Math.ceil(ry); j <= ry; j++)
            for (let k = -Math.ceil(rx); k <= rx; k++) {
              const nx = k / rx,
                ny = j / ry,
                d = 1 - nx * nx - ny * ny;
              if (d < 0) continue;
              const nz = Math.sqrt(d);
              const shade = 0.2 + 0.55 * nz - 0.34 * ny - 0.3 * nx + 0.36 * z;
              point(
                px + k / (scale * 1.85),
                py + j / scale,
                z + radius * nz,
                shade * (!knot && band < 3 && i % 30 < 3 ? 0.58 : 1),
              );
            }
          if (band === 3) break;
        }
      }
    }
    const decay = Math.exp(-dt * 8);
    for (let i = 0; i < light.length; i++) {
      const x = i % cols,
        y = floor(i / cols);
      const noise =
        0.5 +
        0.25 * sin(13 * x + time * 2 + y) +
        0.25 * cos(y * 31 - x + time * 3);
      // Move a narrow band of scrambling characters across the old silhouette.
      let value = light[i];
      if (elapsed < 0.8) {
        const t = min(1, max(0, elapsed * 4 - (2 * x) / cols - 0.2 * noise));
        value =
          (outgoing[i] * (1 - t) + value * t) *
          (1 + 4 * t * (1 - t) * (noise - 0.5));
      }
      memory[i] = max(value, memory[i] * decay);
      const glyph = min(
        11,
        floor(
          memory[i] * 10 + bayer[(x % 2) + 2 * (y % 2)] * 0.19 + noise * 0.39,
        ),
      );
      if (previous[i] === glyph) continue;
      previous[i] = glyph;
      ctx!.clearRect(x * w, y * h, w, h);
      if (glyph) ctx!.drawImage(atlas, glyph * w, 0, w, h, x * w, y * h, w, h);
    }
  }
  return {
    draw,
    resize,
    trail,
    select(index: number, animate: boolean) {
      outgoing.set(memory);
      mode = index;
      elapsed = animate ? 0 : 1;
      if (!animate) {
        memory.fill(0);
        draw(0);
      }
    },
  };
}

/** Point in the 100×100 face viewBox. */
export type Pt = [number, number];

/** One stroke or fill region, matching the prototype's S() shape. */
export type Stroke = {
  p: Pt[];
  c: boolean;
  k: "n" | "m" | "f" | "bd";
  f: string;
  x: string;
  vl: boolean;
  sh: boolean;
};

export function mirror(a: Pt[]): Pt[] {
  return a.map((p) => [100 - p[0], p[1]]);
}

export function circ(cx: number, cy: number, r: number, n = 9): Pt[] {
  const o: Pt[] = [];
  for (let i = 0; i < n; i++) {
    const a = -Math.PI / 2 + (i * 2 * Math.PI) / n;
    o.push([cx + r * Math.cos(a), cy + r * Math.sin(a)]);
  }
  return o;
}

export function S(
  p: Pt[],
  c: 0 | 1,
  k: Stroke["k"],
  f: string = "",
  x: string = "",
  vl: boolean = false,
): Stroke {
  return { p, c: !!c, k, f, x, vl, sh: (x || "").includes("sharp") };
}

export function pair(
  p: Pt[],
  c: 0 | 1,
  k: Stroke["k"],
  f: string = "",
  x: string = "",
  vl: boolean = false,
): Stroke[] {
  return [S(p, c, k, f, x, vl), S(mirror(p), c, k, f, x, vl)];
}

export function cat(...parts: (Stroke | Stroke[])[]): Stroke[] {
  return parts.flat();
}

/** Seeded PRNG from the prototype (Mulberry32-ish). */
export function rng(seed: number): () => number {
  let s = seed | 0;
  return () => {
    s = (s + 0x6d2b79f5) | 0;
    let t = Math.imul(s ^ (s >>> 15), 1 | s);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

export function jit(p: Pt[], amp: number, r: () => number): Pt[] {
  return p.map((q) => [q[0] + (r() - 0.5) * 2 * amp, q[1] + (r() - 0.5) * 2 * amp]);
}

function f1(n: number): string {
  return n.toFixed(1);
}

function spline(P: Pt[], from: number, end: number): string {
  let d = `M${f1(P[from][0])} ${f1(P[from][1])}`;
  for (let i = from; i < end; i++) {
    const p0 = P[i - 1] || P[i];
    const p1 = P[i];
    const p2 = P[i + 1];
    const p3 = P[i + 2] || p2;
    d +=
      ` C${f1(p1[0] + (p2[0] - p0[0]) / 6)} ${f1(p1[1] + (p2[1] - p0[1]) / 6)}` +
      ` ${f1(p2[0] - (p3[0] - p1[0]) / 6)} ${f1(p2[1] - (p3[1] - p1[1]) / 6)}` +
      ` ${f1(p2[0])} ${f1(p2[1])}`;
  }
  return d;
}

/** Wobbled Catmull-Rom path, matching the prototype wob(). */
export function wob(p: Pt[], c: boolean, amp: number, seed: number, sh = false): string {
  const r = rng(seed);
  const J = jit(p, amp, r);
  if (sh) {
    let d = `M${f1(J[0][0])} ${f1(J[0][1])}`;
    for (let i = 1; i < J.length; i++) d += ` L${f1(J[i][0])} ${f1(J[i][1])}`;
    if (c) d += ` L${f1(J[0][0] + 0.6)} ${f1(J[0][1] + 0.4)}`;
    return d;
  }
  if (c) {
    const s = jit([p[0], p[1]], amp * 1.2, r);
    const P = [J[J.length - 1], ...J, s[0], s[1]];
    return spline(P, 1, P.length - 1);
  }
  return spline(J, 0, J.length - 1);
}

export function fillD(p: Pt[]): string {
  const n = p.length;
  const P = [p[n - 1], ...p, p[0], p[1]];
  return `${spline(P, 1, P.length - 2)} Z`;
}

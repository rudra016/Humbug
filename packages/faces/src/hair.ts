import { S, mirror, type Pt, type Stroke } from "./geometry";

/**
 * Hair that sits on the head. Every fill is painted before every line, so a
 * head drawn whole would show its outline through the hair. A face with hair
 * is drawn as a skin fill plus the outline only below the hair (face), the
 * hair is shaped from the head's own contour (cap), and hair that falls past
 * the face is a fill behind the head with only its visible edges drawn
 * (behind).
 */

const CENTER: Pt = [50, 46];

/** Splits a closed head contour (clockwise from the top) at height y: top runs
 * left to right over the crown, bottom right to left round the chin. */
export function split(head: Pt[], at: number): { top: Pt[]; bottom: Pt[] } {
  const n = head.length;
  // A cut exactly through a point would count it twice.
  const y = head.some((p) => p[1] === at) ? at + 0.01 : at;
  let down = -1;
  let up = -1;
  let pDown: Pt = [0, 0];
  let pUp: Pt = [0, 0];
  for (let i = 0; i < n; i++) {
    const a = head[i];
    const b = head[(i + 1) % n];
    if ((a[1] - y) * (b[1] - y) >= 0) continue;
    const t = (y - a[1]) / (b[1] - a[1]);
    const p: Pt = [a[0] + t * (b[0] - a[0]), y];
    if (a[1] < y) {
      down = i;
      pDown = p;
    } else {
      up = i;
      pUp = p;
    }
  }
  if (down < 0 || up < 0) throw new Error(`head contour doesn't cross y=${at}`);
  const walk = (from: number, to: number): Pt[] => {
    const out: Pt[] = [];
    for (let i = (from + 1) % n; ; i = (i + 1) % n) {
      out.push(head[i]);
      if (i === to) break;
    }
    return out;
  };
  return {
    bottom: [pDown, ...walk(down, up), pUp],
    top: [pUp, ...walk(up, down), pDown],
  };
}

/** Pushes points away from the head's centre by d. */
export function puff(pts: Pt[], d: number, c: Pt = CENTER): Pt[] {
  return pts.map(([x, y]) => {
    const dx = x - c[0];
    const dy = y - c[1];
    const len = Math.hypot(dx, dy) || 1;
    return [x + (dx / len) * d, y + (dy / len) * d];
  });
}

/** The head's skin, outlined only below hairY (the outline would otherwise
 * show through the hair). */
export function face(head: Pt[], hairY: number): Stroke[] {
  return [S(head, 1, "n", "skin"), S(split(head, hairY).bottom, 0, "m")];
}

/**
 * Hair on the crown: the head's contour above sideY, pushed out by d (the
 * hair's volume), closed by the hairline, which runs from the right side
 * back to the left. Its ends should meet the contour at about sideY.
 */
export function cap(
  head: Pt[],
  sideY: number,
  d: number,
  hairline: Pt[],
  fill = "hair",
  k: Stroke["k"] = "m",
): Stroke {
  const top = split(head, sideY).top;
  const outer = top.map((p, i) => {
    // Full volume over the crown, easing to the head at the sideburns.
    const ease = Math.min(1, Math.min(i, top.length - 1 - i) / 1.5);
    return puff([p], d * (0.35 + 0.65 * ease))[0];
  });
  return S([...outer, ...hairline], 1, k, fill);
}

/**
 * Hair past the face, behind it: one side's panel (left; the right mirrors
 * it) as a fill under the skin, and its visible edges as lines. outer runs
 * from the temple down the outside to the tip; inner from the tip back in
 * to where it meets the jaw or neck.
 */
export function behind(outer: Pt[], inner: Pt[], fill = "hair"): Stroke[] {
  // The panel's hidden edge runs inside the head, under the skin.
  const hidden: Pt[] = [[40, 60], [40, 30]];
  const panel = [...outer, ...inner.slice(1), ...hidden];
  const edge = [...outer, ...inner.slice(1)];
  return [
    S(panel, 1, "n", fill),
    S(mirror(panel), 1, "n", fill),
    S(edge, 0, "m"),
    S(mirror(edge), 0, "m"),
  ];
}

/** A strand line inside hair, for texture. */
export function strand(p: Pt[]): Stroke {
  return S(p, 0, "f");
}

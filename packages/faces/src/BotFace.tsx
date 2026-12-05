import { circ, fillD, wob, type Pt } from "./geometry";
import type { FaceSize } from "./PersonaFace";

/**
 * The bot under test, drawn in the persona faces' hand-drawn line style
 * (hb-75): a plain robot head in grey ink with no colour, so the people stay
 * the only coloured faces. Static: no boil, blink or reactions. Server-safe.
 */

const LINE = "#8a8178";
const FILL = "#efeae0";
const WIDTH: Record<FaceSize, number> = { 156: 2.1, 72: 2.8, 40: 4.4 };

const HEAD: Pt[] = [
  [34, 29], [50, 28.5], [66, 29], [72.5, 32], [75, 40], [75, 51], [74.5, 63], [71.5, 70.5],
  [63, 73], [50, 73.5], [37, 73], [28.5, 70.5], [25.5, 63], [25, 51], [25, 40], [27.5, 32],
];
const BODY: Pt[] = [[23, 100], [26, 88], [36, 81.5], [50, 80.5], [64, 81.5], [74, 88], [77, 100]];
const LINES: Pt[][] = [
  [[50, 28.5], [50.3, 22], [50, 17]], // antenna
  [[25.5, 44], [20.5, 45], [20, 51], [20.5, 57], [25.5, 58]], // left ear
  [[74.5, 44], [79.5, 45], [80, 51], [79.5, 57], [74.5, 58]], // right ear
  [[44.5, 73.5], [44.5, 77], [44.5, 80.8]], // neck
  [[55.5, 73.5], [55.5, 77], [55.5, 80.8]],
  [[42, 61.5], [50, 62], [58, 61.3]], // mouth
];
const EYES: Pt[] = [[40.5, 48.5], [59.5, 48.5]];

export function BotFace({
  size = 40,
  className,
  "aria-label": ariaLabel = "Bot",
}: {
  size?: FaceSize;
  className?: string;
  "aria-label"?: string;
}) {
  const w = WIDTH[size];
  const line = { fill: "none", stroke: LINE, strokeWidth: w, strokeLinecap: "round", strokeLinejoin: "round" } as const;
  return (
    <svg
      className={className}
      width={size}
      height={size}
      viewBox="0 0 100 100"
      role="img"
      aria-label={ariaLabel || undefined}
      aria-hidden={ariaLabel ? undefined : true}
      style={{ display: "block", overflow: "visible" }}
    >
      <path d={fillD(BODY.concat([[50, 100]]))} fill={FILL} />
      <path d={wob(BODY, false, 0.5, 9101)} {...line} />
      <path d={fillD(HEAD)} fill={FILL} />
      <path d={wob(HEAD, true, 0.5, 9102)} {...line} />
      {LINES.map((p, i) => (
        <path key={i} d={wob(p, false, 0.4, 9110 + i)} {...line} />
      ))}
      <path d={wob(circ(50, 13.5, 3.6, 7), true, 0.3, 9120)} {...line} fill={FILL} />
      {EYES.map(([x, y], i) => (
        <circle key={i} cx={x} cy={y} r={size === 40 ? 4.2 : 3.6} fill={LINE} />
      ))}
    </svg>
  );
}

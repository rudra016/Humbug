"use client";

import {
  useCallback,
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type MutableRefObject,
  type PointerEvent as ReactPointerEvent,
  type ReactNode,
} from "react";
import { circ, fillD, jit, rng, wob, type Pt, type Stroke } from "./geometry";
import { getPersona, type PersonaId } from "./personas";
import "./faces.css";

export type FaceSize = 156 | 72 | 40;

export type PersonaFaceProps = {
  persona: PersonaId;
  size?: FaceSize;
  /** Idle animation delay in seconds (stagger across a set). */
  delay?: number;
  className?: string;
  /** Accessible name; defaults to the persona's name. */
  "aria-label"?: string;
};

type VariFrames = { a: string[]; b: string[] };

function buildVari(strokes: Stroke[], personaId: number, partOffset: number): VariFrames[] {
  const vari: VariFrames[] = [];
  strokes.forEach((s, i) => {
    if (s.k === "n") return;
    const base = personaId * 1000 + partOffset + i * 13;
    const amp = s.k === "f" ? 0.45 : 0.75;
    const v: VariFrames = { a: [], b: [] };
    for (let fr = 0; fr < 3; fr++) {
      v.a.push(wob(s.p, s.c, amp, base + fr * 101, s.sh));
      v.b.push(wob(s.p, s.c, amp * 1.4, base + fr * 101 + 7, s.sh));
    }
    vari.push(v);
  });
  return vari;
}

function strokeClass(s: Stroke): string {
  const kc = s.k === "f" ? " fn" : s.k === "bd" ? " bd" : "";
  const xc = s.x ? ` ${s.x.replace("sharp", "").trim()}` : "";
  const vc = s.vl ? " vl" : "";
  return `ln${kc}${xc}${vc}`.replace(/\s+/g, " ").trim();
}

function HatchDefs({
  personaId,
  hat,
  uid,
}: {
  personaId: number;
  hat: Record<string, string | undefined>;
  uid: string;
}) {
  return (
    <defs>
      {Object.entries(hat).map(([role, col]) => {
        if (!col) return null;
        const w = role === "void" ? 2.4 : 3.2;
        const sw = role === "void" ? 1.5 : 1;
        const opacity = role === "void" ? 0 : 0.14;
        return (
          <pattern
            key={role}
            id={`${uid}-h-${personaId}-${role}`}
            patternUnits="userSpaceOnUse"
            width={w}
            height={w}
            patternTransform="rotate(40)"
          >
            <rect width={w} height={w} fill={col} opacity={opacity} />
            <line
              x1={0}
              y1={0}
              x2={0}
              y2={w}
              stroke={col}
              strokeWidth={sw}
              opacity={0.9}
            />
          </pattern>
        );
      })}
    </defs>
  );
}

function PartFills({
  strokes,
  hat,
  personaId,
  uid,
}: {
  strokes: Stroke[];
  hat: Record<string, string | undefined>;
  personaId: number;
  uid: string;
}) {
  return (
    <>
      {strokes.map((s, i) => {
        if (!(s.f && s.c)) return null;
        const d = fillD(s.p);
        return (
          <g key={`fill-${i}`}>
            <path className={`fl fl-flat r-${s.f}`} d={d} />
            {s.f !== "wht" && hat[s.f] ? (
              <path
                className={`fl fl-hatch r-${s.f}`}
                fill={`url(#${uid}-h-${personaId}-${s.f})`}
                d={d}
              />
            ) : null}
          </g>
        );
      })}
    </>
  );
}

function PartLines({
  strokes,
  pathsRef,
  startIndex,
}: {
  strokes: Stroke[];
  pathsRef: MutableRefObject<(SVGPathElement | null)[]>;
  startIndex: number;
}) {
  let idx = startIndex;
  return (
    <>
      {strokes.map((s, i) => {
        if (s.k === "n") return null;
        const current = idx;
        idx += 1;
        const cls = strokeClass(s);
        return (
          <g key={`line-${i}`}>
            <path
              className={cls}
              ref={(el) => {
                pathsRef.current[current * 2] = el;
              }}
            />
            {s.k !== "f" ? (
              <path
                className={`${cls} p2`}
                ref={(el) => {
                  pathsRef.current[current * 2 + 1] = el;
                }}
              />
            ) : null}
          </g>
        );
      })}
    </>
  );
}

/** An open eye drawn by hand (hb-76): a slightly uneven, wobbled ring with
 * a small irregular pupil, seeded per face and side so it never changes
 * between renders. Perfect circles looked machine-made next to the lines. */
function ringEye(personaId: number, side: number): { ring: string; pupil: string } {
  const seed = personaId * 1000 + 700 + side * 31;
  const r = rng(seed);
  const rx = 5.2 + (r() - 0.5) * 0.6;
  const ry = 4.9 + (r() - 0.5) * 0.6;
  const ring = circ(0, 0, 1, 8).map(([x, y]): Pt => [x * rx, y * ry]);
  const pupil = jit(circ(0, 0.2, 1.9, 6), 0.28, rng(seed + 1));
  return { ring: wob(ring, true, 0.32, seed + 2), pupil: fillD(pupil) };
}

function Eyes({ kind, pos, personaId }: { kind: string; pos: Pt[]; personaId: number }) {
  return (
    <g className="eyes">
      {pos.map((pt, i) => {
        let inner: ReactNode;
        if (kind === "dot") inner = <circle className="ef" r={2.3} />;
        else if (kind === "dotv") inner = <circle className="efv" r={2.1} />;
        else if (kind === "bar") inner = <path className="eb" d="M-5 0 H5" />;
        else {
          const eye = ringEye(personaId, i);
          inner = (
            <>
              <path className="er" d={eye.ring} />
              <g className="pup">
                <path className="ef" d={eye.pupil} />
              </g>
            </>
          );
        }
        return (
          <g key={i} transform={`translate(${pt[0]} ${pt[1]})`}>
            <g className={`eye ${i ? "r" : "l"}`}>{inner}</g>
          </g>
        );
      })}
    </g>
  );
}

function Mark({ kind }: { kind: string }) {
  if (kind === "question") {
    return (
      <text
        className="mk"
        x={86}
        y={22}
        fontSize={28}
        fontWeight={800}
        textAnchor="middle"
        fontFamily="Bricolage Grotesque, sans-serif"
      >
        ?
      </text>
    );
  }
  if (kind === "anger") {
    return (
      <g className="mk">
        <path
          d="M76 14 Q80 15 80 19 M90 14 Q86 15 86 19 M76 26 Q80 25 80 21 M90 26 Q86 25 86 21"
          fill="none"
          stroke="currentColor"
          style={{ stroke: "var(--hf-acc)" }}
          strokeWidth={2.6}
          strokeLinecap="round"
        />
      </g>
    );
  }
  if (kind === "dots") {
    return (
      <g className="mk">
        <circle cx={72} cy={10} r={2.6} />
        <circle cx={81} cy={10} r={2.6} />
        <circle cx={90} cy={10} r={2.6} />
      </g>
    );
  }
  return null;
}

function prefersReducedMotion(): boolean {
  if (typeof window === "undefined") return false;
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export function PersonaFace({
  persona,
  size = 156,
  delay = 0,
  className,
  "aria-label": ariaLabel,
}: PersonaFaceProps) {
  const def = getPersona(persona);
  const uid = useId().replace(/:/g, "");
  const svgRef = useRef<SVGSVGElement>(null);
  const trackRef = useRef<SVGGElement>(null);
  const pathsRef = useRef<(SVGPathElement | null)[]>([]);
  const mouthARef = useRef<SVGPathElement>(null);
  const mouthBRef = useRef<SVGPathElement>(null);
  const easeRef = useRef(0);
  const frameRef = useRef(-1);
  const reducedRef = useRef(false);
  const activeRef = useRef(false);

  const [active, setActive] = useState(false);
  const [blinking, setBlinking] = useState(false);
  const tapTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const hoverRef = useRef(false);
  const focusRef = useRef(false);
  const tapRef = useRef(false);

  const torsoVari = useMemo(() => buildVari(def.torso, def.id, 0), [def]);
  const headVari = useMemo(() => buildVari(def.head, def.id, 500), [def]);
  const allVari = useMemo(() => [...torsoVari, ...headVari], [torsoVari, headVari]);

  const syncActive = useCallback(() => {
    const next = hoverRef.current || focusRef.current || tapRef.current;
    activeRef.current = next;
    setActive(next);
  }, []);

  const applyStrokes = useCallback(
    (frame: number) => {
      for (let i = 0; i < allVari.length; i++) {
        const v = allVari[i];
        const a = pathsRef.current[i * 2];
        const b = pathsRef.current[i * 2 + 1];
        if (a) a.setAttribute("d", v.a[frame]);
        if (b) b.setAttribute("d", v.b[frame]);
      }
    },
    [allVari],
  );

  const drawMouth = useCallback(
    (ease: number, frame: number) => {
      const n = def.mouth.n;
      const h = def.mouth.h;
      const t = ease * ease * (3 - 2 * ease);
      const pts: Pt[] = [];
      for (let i = 0; i < n.length; i++) {
        pts.push([n[i][0] + (h[i][0] - n[i][0]) * t, n[i][1] + (h[i][1] - n[i][1]) * t]);
      }
      const s = def.id * 977 + frame * 101;
      if (mouthARef.current) mouthARef.current.setAttribute("d", wob(pts, false, 0.35, s));
      if (mouthBRef.current) mouthBRef.current.setAttribute("d", wob(pts, false, 0.5, s + 7));
    },
    [def],
  );

  useEffect(() => {
    reducedRef.current = prefersReducedMotion();
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    const onChange = () => {
      reducedRef.current = mq.matches;
    };
    mq.addEventListener("change", onChange);

    let raf = 0;
    const loop = (now: number) => {
      const reduced = reducedRef.current;
      const f = reduced ? 0 : Math.floor(now / 150) % 3;
      const on = activeRef.current;
      const tg = on ? 1 : 0;
      let changed = false;
      if (Math.abs(tg - easeRef.current) > 0.003) {
        easeRef.current += (tg - easeRef.current) * (reduced ? 1 : 0.2);
        changed = true;
      } else if (easeRef.current !== tg) {
        easeRef.current = tg;
        changed = true;
      }
      const fr = on ? f : 0;
      if (fr !== frameRef.current) {
        frameRef.current = fr;
        applyStrokes(fr);
        changed = true;
      }
      if (changed) drawMouth(easeRef.current, frameRef.current < 0 ? 0 : frameRef.current);
      raf = requestAnimationFrame(loop);
    };
    // Seed frame 0 immediately so paths have geometry before first paint settles.
    frameRef.current = 0;
    applyStrokes(0);
    drawMouth(0, 0);
    raf = requestAnimationFrame(loop);

    return () => {
      cancelAnimationFrame(raf);
      mq.removeEventListener("change", onChange);
    };
  }, [applyStrokes, drawMouth]);

  // Cursor-following eyes.
  useEffect(() => {
    let pending = false;
    let mx: number | null = null;
    let my: number | null = null;

    const aim = () => {
      pending = false;
      const track = trackRef.current;
      const svg = svgRef.current;
      if (!track || !svg) return;
      if (mx === null || my === null) {
        track.style.transform = "translate(0px,0px)";
        return;
      }
      const r = svg.getBoundingClientRect();
      const cx = r.left + r.width / 2;
      const cy = r.top + (r.height * def.fy) / 100;
      const vx = mx - cx;
      const vy = my - cy;
      const d = Math.hypot(vx, vy) || 1;
      const k = Math.min(1, d / 220);
      track.style.transform = `translate(${((vx / d) * k * def.trk).toFixed(2)}px,${((vy / d) * k * def.trk * 0.9).toFixed(2)}px)`;
    };

    const onMove = (e: PointerEvent) => {
      mx = e.clientX;
      my = e.clientY;
      if (!pending) {
        pending = true;
        requestAnimationFrame(aim);
      }
    };
    const onLeave = () => {
      mx = null;
      my = null;
      if (!pending) {
        pending = true;
        requestAnimationFrame(aim);
      }
    };

    window.addEventListener("pointermove", onMove);
    document.documentElement.addEventListener("pointerleave", onLeave);
    return () => {
      window.removeEventListener("pointermove", onMove);
      document.documentElement.removeEventListener("pointerleave", onLeave);
    };
  }, [def.fy, def.trk]);

  // Blink.
  useEffect(() => {
    if (prefersReducedMotion()) return;
    const id = setInterval(() => {
      if (prefersReducedMotion()) return;
      setBlinking(true);
      setTimeout(() => setBlinking(false), 130);
    }, 2800 + Math.random() * 1200);
    return () => clearInterval(id);
  }, []);

  useEffect(() => {
    return () => {
      if (tapTimer.current) clearTimeout(tapTimer.current);
    };
  }, []);

  const onPointerEnter = (e: ReactPointerEvent) => {
    if (e.pointerType !== "touch") {
      hoverRef.current = true;
      syncActive();
    }
  };
  const onPointerLeave = () => {
    hoverRef.current = false;
    syncActive();
  };
  const onFocus = () => {
    focusRef.current = true;
    syncActive();
  };
  const onBlur = () => {
    focusRef.current = false;
    syncActive();
  };
  const onClick = () => {
    tapRef.current = true;
    syncActive();
    if (tapTimer.current) clearTimeout(tapTimer.current);
    tapTimer.current = setTimeout(() => {
      tapRef.current = false;
      syncActive();
    }, 1800);
  };

  const style = {
    "--hf-skin": def.col.skin || "#f6caa7",
    "--hf-main": def.col.main,
    "--hf-hair": def.col.hair || "#43322a",
    "--hf-lens": def.col.lens || "#cdeaf3",
    "--hf-d": `${delay}s`,
  } as CSSProperties;

  const mouthVl = def.mouth.vl ? " vl" : "";
  const classes = [
    "humbug-face",
    blinking ? "blink" : "",
    active ? "on" : "",
    className || "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <svg
      ref={svgRef}
      className={classes}
      data-size={size}
      data-persona={def.id}
      data-reaction={def.meta.reaction}
      viewBox="0 0 100 100"
      role="img"
      aria-label={ariaLabel ?? def.name}
      tabIndex={0}
      style={style}
      onPointerEnter={onPointerEnter}
      onPointerLeave={onPointerLeave}
      onFocus={onFocus}
      onBlur={onBlur}
      onClick={onClick}
    >
      <HatchDefs personaId={def.id} hat={def.hat} uid={uid} />
      <g className="torso">
        <PartFills strokes={def.torso} hat={def.hat} personaId={def.id} uid={uid} />
        <PartLines strokes={def.torso} pathsRef={pathsRef} startIndex={0} />
      </g>
      <g className="head">
        <PartFills strokes={def.head} hat={def.hat} personaId={def.id} uid={uid} />
        <PartLines strokes={def.head} pathsRef={pathsRef} startIndex={torsoVari.length} />
        <g className="track" ref={trackRef}>
          <Eyes kind={def.eyes.t} pos={def.eyes.pos} personaId={def.id} />
        </g>
        <path className={`ln mo${mouthVl}`} ref={mouthARef} />
        <path className={`ln p2 mo${mouthVl}`} ref={mouthBRef} />
      </g>
      <Mark kind={def.mark} />
    </svg>
  );
}

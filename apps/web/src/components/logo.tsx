/**
 * The Humbug mark (hb-78): a sceptical face in a speech bubble, the look a
 * confused customer gives a bad bot. Redrawn from design/logo-concept-
 * speech-bubble.png in the persona faces' wobbly line style, with features
 * big enough to read at 16 px. app/icon.svg carries the same paths.
 */

const INK = "#1c1a18";
const ACCENT = "#d9480f";
const PAPER = "#f6f3ec";

const P = {
  bubble: "M8.32 56.81 C9.08 54.25 12.65 44.82 12.88 41.46 C13.11 38.09 10.59 38.78 9.73 36.63 C8.87 34.48 7.66 31.26 7.71 28.57 C7.76 25.89 8.75 23.03 10.03 20.54 C11.3 18.05 13.2 15.48 15.37 13.61 C17.53 11.74 20.12 10.28 23.04 9.3 C25.95 8.31 29.56 7.71 32.84 7.69 C36.12 7.67 39.72 8.14 42.7 9.18 C45.68 10.21 48.54 11.97 50.71 13.88 C52.88 15.8 54.55 18.24 55.7 20.66 C56.84 23.09 57.58 25.89 57.58 28.44 C57.59 30.99 56.87 33.5 55.71 35.98 C54.55 38.45 52.86 41.42 50.61 43.29 C48.36 45.16 45.14 46.17 42.23 47.19 C39.31 48.21 36.24 49.38 33.11 49.4 C29.99 49.43 25.65 48 23.5 47.35 C21.35 46.69 22.76 43.91 20.23 45.49 C17.7 47.07 10.31 54.92 8.32 56.81 Z",
  eyeL: "M27.73 29.75 C27.68 30.59 26.95 31.8 26.29 32.29 C25.63 32.78 24.5 32.84 23.78 32.67 C23.05 32.51 22.3 31.99 21.93 31.29 C21.55 30.6 21.2 29.22 21.52 28.51 C21.83 27.8 22.98 27.27 23.83 27.06 C24.68 26.84 25.95 26.77 26.6 27.22 C27.25 27.67 27.79 28.9 27.73 29.75 Z",
  eyeR: "M44.96 29.52 C44.92 30.34 44.11 31.87 43.37 32.41 C42.64 32.96 41.39 33 40.55 32.81 C39.72 32.62 38.64 31.99 38.36 31.27 C38.09 30.55 38.45 29.28 38.9 28.51 C39.36 27.74 40.31 26.82 41.09 26.64 C41.87 26.46 42.93 26.97 43.58 27.45 C44.22 27.93 44.99 28.69 44.96 29.52 Z",
  browL: "M18.05 21.97 C19.07 21.96 22.21 21.86 24.2 21.87 C26.19 21.87 29.02 21.98 29.98 22",
  browR: "M35.39 19.85 C36.03 19.29 37.89 17.25 39.24 16.52 C40.58 15.79 42.09 15.26 43.48 15.45 C44.87 15.64 46.89 17.28 47.57 17.64",
  mouth: "M25.71 39.18 C26.89 39.06 30.46 38.64 32.8 38.47 C35.14 38.3 38.58 38.21 39.74 38.16",
};

export function LogoMark({ size = 24, className }: { size?: number; className?: string }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      aria-hidden
    >
      <path d={P.bubble} fill={PAPER} stroke={INK} strokeWidth={4.2} />
      <path d={P.browL} stroke={INK} strokeWidth={3.8} />
      <path d={P.browR} stroke={ACCENT} strokeWidth={3.8} />
      <path d={P.eyeL} fill={INK} />
      <path d={P.eyeR} fill={INK} />
      <path d={P.mouth} stroke={INK} strokeWidth={3.6} />
    </svg>
  );
}

/** Mark plus the name in the display face. `size` is the mark's size. */
export function Logo({ size = 24, className = "" }: { size?: number; className?: string }) {
  return (
    <span className={`inline-flex items-center gap-2 font-display font-semibold tracking-tight ${className}`}>
      <LogoMark size={size} />
      Humbug
    </span>
  );
}

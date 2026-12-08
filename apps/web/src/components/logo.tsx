import { useId } from "react";

/**
 * The Humbug mark (owner's pick, 2026-12-08, hb-148): a humbug, the striped
 * boiled sweet, drawn in the persona faces' wobbly pencil line. Ink stripes
 * with the accent in the middle; it reads as stripes even at 16 px.
 * app/icon.svg and app/apple-icon.png carry the same paths.
 */

const INK = "#1c1a18";
const ACCENT = "#d9480f";
const PAPER = "#f6f3ec";

export const SWEET = {
  outline: "M31.69 8.62 C35.64 8.56 40.11 10.74 43.64 12.93 C47.17 15.13 50.82 18.54 52.86 21.79 C54.90 25.04 55.91 29.03 55.87 32.46 C55.84 35.88 54.64 39.33 52.63 42.35 C50.61 45.36 47.30 48.36 43.79 50.54 C40.28 52.73 35.46 55.41 31.55 55.45 C27.65 55.48 23.70 52.98 20.36 50.76 C17.02 48.55 13.54 45.33 11.51 42.16 C9.48 38.98 8.36 35.11 8.19 31.72 C8.01 28.33 8.48 24.90 10.45 21.83 C12.41 18.76 16.43 15.51 19.97 13.30 C23.51 11.10 27.75 8.68 31.69 8.62 Z",
  stripes: [
    "M-12.30 62.60 C-7.28 57.56 7.81 42.52 17.83 32.33 C27.86 22.14 42.85 6.61 47.85 1.46",
    "M1.70 61.51 C6.66 56.65 21.50 42.24 31.45 32.38 C41.41 22.52 56.45 7.36 61.45 2.36",
    "M15.70 61.62 C20.79 56.75 36.18 42.35 46.28 32.42 C56.37 22.50 71.26 7.12 76.25 2.06",
  ],
};

export function LogoMark({ size = 24, className }: { size?: number; className?: string }) {
  const clip = `sweet-${useId().replace(/[^a-zA-Z0-9-]/g, "")}`;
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
      <defs>
        <clipPath id={clip}>
          <path d={SWEET.outline} />
        </clipPath>
      </defs>
      <path d={SWEET.outline} fill={PAPER} />
      <g clipPath={`url(#${clip})`}>
        {SWEET.stripes.map((d, i) => (
          <path key={i} d={d} stroke={i === 1 ? ACCENT : INK} strokeWidth={6} />
        ))}
      </g>
      <path d={SWEET.outline} stroke={INK} strokeWidth={4} />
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

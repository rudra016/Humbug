import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { SWEET } from "@/components/logo";

// Shared pieces of the OG images (hb-148): fonts, colours and the mark, in
// the shapes next/og (satori) can draw.

export const OG_SIZE = { width: 1200, height: 630 };

export const C = {
  paper: "#f6f3ec",
  card: "#fbf9f4",
  sunk: "#efeae0",
  ink: "#1c1a18",
  ink2: "#57504a",
  ink3: "#8a8178",
  line: "rgba(28,26,24,0.12)",
  accent: "#d9480f",
  pass: "#4d7a4f",
  fail: "#b5443a",
};

const dir = join(process.cwd(), "assets/fonts");
const [display, body, bodyMedium] = await Promise.all([
  readFile(join(dir, "BricolageGrotesque-SemiBold.ttf")),
  readFile(join(dir, "HankenGrotesk-Regular.ttf")),
  readFile(join(dir, "HankenGrotesk-Medium.ttf")),
]);

export const OG_FONTS = [
  { name: "Bricolage", data: display, style: "normal" as const, weight: 600 as const },
  { name: "Hanken", data: body, style: "normal" as const, weight: 400 as const },
  { name: "Hanken", data: bodyMedium, style: "normal" as const, weight: 500 as const },
];

/** The sweet as an image, so the stripes' clip path survives. */
export function sweetSrc(): string {
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none" stroke-linecap="round" stroke-linejoin="round"><defs><clipPath id="s"><path d="${SWEET.outline}"/></clipPath></defs><path d="${SWEET.outline}" fill="${C.paper}"/><g clip-path="url(#s)" stroke-width="6">${SWEET.stripes
    .map((d, i) => `<path d="${d}" stroke="${i === 1 ? C.accent : C.ink}"/>`)
    .join("")}</g><path d="${SWEET.outline}" stroke="${C.ink}" stroke-width="4"/></svg>`;
  return `data:image/svg+xml;base64,${Buffer.from(svg).toString("base64")}`;
}

export function Wordmark({ size = 40 }: { size?: number }) {
  return (
    <div style={{ display: "flex", alignItems: "center", gap: size * 0.3 }}>
      {/* eslint-disable-next-line @next/next/no-img-element -- next/og draws plain <img> */}
      <img src={sweetSrc()} width={size * 1.25} height={size * 1.25} alt="" />
      <span style={{ fontFamily: "Bricolage", fontSize: size, color: C.ink, letterSpacing: -0.5 }}>Humbug</span>
    </div>
  );
}

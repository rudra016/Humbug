import { ImageResponse } from "next/og";
import { C, OG_FONTS, OG_SIZE, Wordmark, sweetSrc } from "@/lib/og/brand";
import { HEADLINE } from "@/lib/site";

// The share image for every page that doesn't make its own (hb-148).

export const alt = "Humbug: find out who your chatbot leaves behind. Test your bot free at humbug.rudrakumar.in.";
export const size = OG_SIZE;
export const contentType = "image/png";

export default function Image() {
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          background: C.paper,
          padding: "64px 72px",
          fontFamily: "Hanken",
        }}
      >
        <div style={{ display: "flex", flexDirection: "column", justifyContent: "space-between", flex: 1 }}>
          <Wordmark size={40} />
          <div
            style={{
              fontFamily: "Bricolage",
              fontSize: 84,
              lineHeight: 1.02,
              letterSpacing: -2.5,
              color: C.ink,
              maxWidth: 720,
            }}
          >
            {HEADLINE}
          </div>
          <div style={{ display: "flex", alignItems: "center", gap: 28 }}>
            <div
              style={{
                display: "flex",
                background: C.accent,
                color: "#fff8f2",
                fontSize: 30,
                fontWeight: 500,
                padding: "16px 30px",
                borderRadius: 12,
              }}
            >
              Test your bot free →
            </div>
            <span style={{ fontSize: 26, color: C.ink3 }}>humbug.rudrakumar.in</span>
          </div>
        </div>
        <div style={{ display: "flex", alignItems: "center", justifyContent: "center", width: 300 }}>
          <img src={sweetSrc()} width={260} height={260} alt="" />
        </div>
      </div>
    ),
    { ...size, fonts: OG_FONTS },
  );
}

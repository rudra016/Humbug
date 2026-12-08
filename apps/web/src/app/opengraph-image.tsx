import { ImageResponse } from "next/og";
import { C, OG_FONTS, OG_SIZE, Wordmark, sweetSrc } from "@/lib/og/brand";
import { HEADLINE } from "@/lib/site";

// The share image for every page that doesn't make its own (hb-148).

export const alt = "Humbug: find out who your chatbot leaves behind. Simulated customers test your bot.";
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
          <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
            <div
              style={{
                fontFamily: "Bricolage",
                fontSize: 76,
                lineHeight: 1.04,
                letterSpacing: -2,
                color: C.ink,
                maxWidth: 760,
              }}
            >
              {HEADLINE}
            </div>
            <div style={{ fontSize: 30, lineHeight: 1.35, color: C.ink2, maxWidth: 720 }}>
              Simulated customers talk to your bot several times each. See who left helped, who got stuck, and what
              it did unasked.
            </div>
          </div>
          <div style={{ display: "flex", gap: 28, fontSize: 24, color: C.ink3 }}>
            <span style={{ fontWeight: 500, color: C.ink2 }}>humbug.rudrakumar.in</span>
            <span>Open source</span>
            <span>Any model provider</span>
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

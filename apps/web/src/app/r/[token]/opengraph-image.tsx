import { ImageResponse } from "next/og";
import { C, OG_FONTS, OG_SIZE, Wordmark } from "@/lib/og/brand";
import { publicApiGet } from "@/lib/public-api";
import type { PublicRoundReport } from "@/lib/round-types";

// A shared round's own share image (hb-148): the project, the round and how
// its runs went, so a link pasted into Slack says what it is.

export const alt = "A Humbug round report: how simulated customers got on with a chatbot.";
export const size = OG_SIZE;
export const contentType = "image/png";

export default async function Image({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  const res = await publicApiGet<PublicRoundReport>(`/public/reports/${encodeURIComponent(token)}`);
  const data = res.ok ? res.data : null;

  const results = (data?.personas ?? []).flatMap((p) => p.run_results ?? []).filter((r) => r.result);
  const passed = results.filter((r) => r.result === "pass").length;
  const personas = (data?.personas ?? []).slice(0, 5).map((p) => {
    const runs = (p.run_results ?? []).filter((r) => r.result);
    const failed = runs.some((r) => r.result === "fail");
    return { name: p.persona.name, scored: runs.length > 0, failed };
  });

  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          background: C.paper,
          padding: "60px 72px",
          fontFamily: "Hanken",
          color: C.ink,
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <Wordmark size={34} />
          <span style={{ fontSize: 24, color: C.ink3 }}>Round report</span>
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
          <div style={{ fontSize: 30, color: C.ink2 }}>{data ? data.project.name : "A shared report"}</div>
          <div style={{ fontFamily: "Bricolage", fontSize: 72, letterSpacing: -2, lineHeight: 1.05 }}>
            {data ? data.round.label || "Round" : "This link isn’t shared any more"}
          </div>
          {results.length > 0 ? (
            <div style={{ display: "flex", alignItems: "baseline", gap: 14, fontSize: 34, marginTop: 6 }}>
              <span style={{ fontFamily: "Bricolage", fontSize: 56, color: passed === results.length ? C.pass : C.ink }}>
                {passed} of {results.length}
              </span>
              <span style={{ color: C.ink2 }}>runs passed</span>
            </div>
          ) : null}
        </div>

        <div style={{ display: "flex", flexWrap: "wrap", gap: 12 }}>
          {personas.map((p) => (
            <div
              key={p.name}
              style={{
                display: "flex",
                alignItems: "center",
                gap: 10,
                background: C.card,
                border: `1px solid ${C.line}`,
                borderRadius: 14,
                padding: "10px 18px",
                fontSize: 24,
              }}
            >
              <span>{p.name}</span>
              <span style={{ fontWeight: 500, color: !p.scored ? C.ink3 : p.failed ? C.fail : C.pass }}>
                {!p.scored ? "not scored" : p.failed ? "failed" : "passed"}
              </span>
            </div>
          ))}
        </div>
      </div>
    ),
    { ...size, fonts: OG_FONTS },
  );
}

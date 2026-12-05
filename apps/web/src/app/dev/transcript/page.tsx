"use client";

import { TranscriptViewer } from "@/components/transcript-viewer";
import { TRANSCRIPT_FIXTURES } from "@/lib/fixtures/transcripts";

export default function DevTranscriptPage() {
  return (
    <main className="mx-auto max-w-3xl px-5 py-8 pb-14">
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">
        Dev · transcript viewer
      </p>
      <h1 className="mt-2 font-display text-4xl font-semibold tracking-tight">
        One run, faces speaking
      </h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        Fixture runs against the runs/scores contract. Persona turns carry a 40px face;
        scores sit in the header; evidence marks the turn it quotes.
      </p>

      <div className="mt-10 space-y-8">
        {TRANSCRIPT_FIXTURES.map((view) => (
          <section key={view.run.id}>
            <p className="mb-2 font-mono text-[11px] uppercase tracking-[0.12em] text-ink-3">
              Fixture · {view.run.status}
              {view.scores.some((s) => s.verdict === "FAIL") ? " · failing" : ""}
              {view.run.status === "done" &&
              view.scores.length > 0 &&
              !view.scores.some((s) => s.verdict === "FAIL" || (s.value != null && s.value < 3))
                ? " · passing"
                : ""}
            </p>
            <TranscriptViewer view={view} />
          </section>
        ))}
      </div>
    </main>
  );
}

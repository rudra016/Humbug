"use client";

import { TranscriptViewer } from "@/components/transcript-viewer";
import { TRANSCRIPT_FIXTURES } from "@/lib/fixtures/transcripts";

export default function DevTranscriptPage() {
  return (
    <main className="mx-auto max-w-3xl px-5 py-8 pb-14">
      <h1 className="font-display text-4xl font-semibold tracking-tight">
        One run, faces speaking
      </h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        Fixture runs against the runs/scores contract. Persona turns carry a 40px face;
        scores and reasons sit above the transcript; findings sit beside their turns.
      </p>

      <div className="mt-10 space-y-8">
        {TRANSCRIPT_FIXTURES.map((view) => (
          <section key={view.run.id}>
            <div className="mb-2 flex items-baseline justify-between gap-3">
              <h2 className="text-[15px] font-medium text-ink">
                {view.run.persona.name}
                <span className="font-normal text-ink-3">
                  {" "}
                  · {fixtureQualifier(view)}
                </span>
              </h2>
            </div>
            <TranscriptViewer view={view} />
          </section>
        ))}
      </div>
    </main>
  );
}

function fixtureQualifier(view: (typeof TRANSCRIPT_FIXTURES)[number]): string {
  if (view.run.status === "done") {
    const failing =
      view.scores.some((s) => s.verdict === "FAIL") ||
      view.scores.some((s) => s.value != null && s.value < 3);
    return failing ? "failing fixture" : "passing fixture";
  }
  return `${view.run.status} fixture`;
}

"use client";

import { RoundReportPanel } from "@/app/dashboard/projects/[slug]/rounds/[id]/round-report";
import { ROUND_REPORT_FIXTURE } from "@/lib/fixtures/round-report";

export default function DevReportPage() {
  return (
    <main className="mx-auto max-w-4xl px-5 py-8 pb-14">
      <h1 className="font-display text-4xl font-semibold tracking-tight">Round report</h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        Fixture against the report contract: persona rows, issues by severity, links to turns.
      </p>
      <RoundReportPanel
        slug="demo"
        roundId={ROUND_REPORT_FIXTURE.round.id}
        report={ROUND_REPORT_FIXTURE}
        runs={[]}
        canWrite={false}
        scoring={false}
      />
    </main>
  );
}

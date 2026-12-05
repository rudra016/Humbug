"use client";

import { RoundReportPanel } from "@/app/dashboard/projects/[slug]/rounds/[id]/round-report";
import { ROUND_FIXTURES } from "@/lib/fixtures/round-report";

export default function DevReportPage() {
  return (
    <main className="mx-auto max-w-6xl px-5 py-8 pb-14">
      <h1 className="font-display text-4xl font-semibold tracking-tight">Round report</h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        One round at three moments, from fixtures against the report contract.
      </p>
      {ROUND_FIXTURES.map((f) => (
        <section key={f.title} className="mt-10">
          <h2 className="font-display text-xl font-semibold">{f.title}</h2>
          <RoundReportPanel
            slug="demo"
            roundId={f.report.round.id}
            report={f.report}
            runs={f.runs}
            canWrite={false}
            roundStatus={f.report.round.status}
            hasValidator={Boolean(f.report.round.validator)}
          />
        </section>
      ))}
    </main>
  );
}

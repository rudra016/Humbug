import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Logo } from "@/components/logo";
import { StatusPill } from "@/components/status-pill";
import { RoundReportPanel } from "@/app/dashboard/projects/[slug]/rounds/[id]/round-report";
import { publicApiGet } from "@/lib/public-api";
import type { PublicRoundReport, RoundReport } from "@/lib/round-types";

type PageProps = { params: Promise<{ token: string }> };

export default function SharedRoundPage({ params }: PageProps) {
  return (
    <Suspense fallback={<p className="p-6 text-ink-2">Loading shared report…</p>}>
      <SharedRoundBody params={params} />
    </Suspense>
  );
}

async function SharedRoundBody({ params }: PageProps) {
  const { token } = await params;
  const res = await publicApiGet<PublicRoundReport>(
    `/public/reports/${encodeURIComponent(token)}`,
  );

  if (!res.ok) {
    if (res.status === 404) notFound();
    return (
      <main className="mx-auto max-w-6xl flex-1 px-6 py-10">
        <p className="text-sm text-fail" role="alert">
          {res.error || "Couldn’t load this shared report."}
        </p>
      </main>
    );
  }

  const data = res.data;
  const report: RoundReport = {
    round: data.round,
    personas: data.personas ?? [],
    errors: [],
  };
  const runs = Array.isArray(data.runs) ? data.runs : [];

  return (
    <main className="mx-auto max-w-6xl flex-1 px-6 py-8 pb-16">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Link href="/" aria-label="Humbug home" className="text-ink">
          <Logo size={28} className="text-[18px]" />
        </Link>
        <Link
          href="/"
          className="text-[13px] text-ink-3 underline-offset-2 hover:text-ink hover:underline"
        >
          Tested with Humbug
        </Link>
      </div>

      <div className="mt-8 flex flex-wrap items-center gap-x-3 gap-y-1">
        <h1 className="font-display text-3xl font-semibold tracking-tight">
          {data.round.label || "Round"}
        </h1>
        <StatusPill status={data.round.status} />
      </div>
      <p className="mt-2 text-sm text-ink-2">
        Shared report for <span className="text-ink">{data.project.name}</span>
      </p>

      <RoundReportPanel
        slug="shared"
        roundId={data.round.id}
        report={report}
        runs={runs}
        canWrite={false}
        roundStatus={data.round.status}
        hasValidator={Boolean(data.round.validator)}
        runHref={(runId, turn) => {
          const base = `/r/${encodeURIComponent(token)}/runs/${encodeURIComponent(runId)}`;
          return turn != null ? `${base}#turn-${turn}` : base;
        }}
      />
    </main>
  );
}

import { Suspense } from "react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Logo } from "@/components/logo";
import { StatusPill } from "@/components/status-pill";
import { RoundReportPanel } from "@/app/dashboard/projects/[slug]/rounds/[id]/round-report";
import { publicApiGet } from "@/lib/public-api";
import type { PublicRoundReport, RoundReport } from "@/lib/round-types";
import { PageLoader } from "@/components/page-loader";

type PageProps = { params: Promise<{ token: string }> };

// A shared report's title and summary for link previews; never indexed, as
// the link is private (hb-148). Its share image is ./opengraph-image.tsx.
export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { token } = await params;
  const res = await publicApiGet<PublicRoundReport>(`/public/reports/${encodeURIComponent(token)}`);
  const robots = { index: false, follow: false };
  if (!res.ok) return { title: "Shared report", robots };
  const { project, round, personas } = res.data;
  const results = (personas ?? []).flatMap((p) => p.run_results ?? []).filter((r) => r.result);
  const passed = results.filter((r) => r.result === "pass").length;
  const title = `${round.label || "Round"} · ${project.name}`;
  const description = results.length
    ? `${passed} of ${results.length} runs passed. Simulated customers talked to ${project.name}; read every conversation and verdict.`
    : `Simulated customers talked to ${project.name}; read every conversation and verdict.`;
  return { title, description, robots, openGraph: { title, description }, twitter: { card: "summary_large_image", title, description } };
}

export default function SharedRoundPage({ params }: PageProps) {
  return (
    <Suspense fallback={<main className="mx-auto max-w-6xl flex-1 px-6 py-8"><PageLoader label="Loading shared report…" /></main>}>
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
        runHrefBase={`/r/${encodeURIComponent(token)}/runs/`}
      />
    </main>
  );
}

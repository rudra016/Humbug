import { Suspense } from "react";
import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { BackLink } from "@/components/back-link";
import { Logo } from "@/components/logo";
import { TranscriptViewer } from "@/components/transcript-viewer";
import { publicApiGet } from "@/lib/public-api";
import type { RunView } from "@/lib/run-types";
import { PageLoader } from "@/components/page-loader";

export const metadata: Metadata = { title: "Shared conversation", robots: { index: false, follow: false } };

type PageProps = { params: Promise<{ token: string; id: string }> };

export default function SharedRunPage({ params }: PageProps) {
  return (
    <Suspense fallback={<main className="mx-auto max-w-6xl flex-1 px-6 py-8"><PageLoader label="Loading conversation…" /></main>}>
      <SharedRunBody params={params} />
    </Suspense>
  );
}

async function SharedRunBody({ params }: PageProps) {
  const { token, id } = await params;
  const res = await publicApiGet<RunView>(
    `/public/reports/${encodeURIComponent(token)}/runs/${encodeURIComponent(id)}`,
  );

  if (!res.ok) {
    if (res.status === 404) notFound();
    return (
      <main className="mx-auto max-w-6xl flex-1 px-6 py-10">
        <p className="text-sm text-fail" role="alert">
          {res.error || "Couldn’t load this transcript."}
        </p>
      </main>
    );
  }

  const view = res.data;
  const safeView: RunView = {
    ...view,
    run: {
      ...view.run,
      transcript: Array.isArray(view.run.transcript) ? view.run.transcript : [],
      error: view.run.error ?? null,
      input_tokens: view.run.input_tokens ?? 0,
      output_tokens: view.run.output_tokens ?? 0,
      cost_microusd: view.run.cost_microusd ?? 0,
    },
    scores: Array.isArray(view.scores) ? view.scores : [],
  };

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

      <div className="mt-6">
        <BackLink href={`/r/${encodeURIComponent(token)}`} label="Shared report" />
      </div>

      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Transcript</h1>
      <p className="mt-2 text-sm text-ink-2">
        <span className="text-ink">{safeView.run.persona.name}</span>
        <span className="text-ink-3"> · </span>
        repeat {safeView.run.repeat_index}
      </p>

      <div className="mt-6">
        <TranscriptViewer view={safeView} />
      </div>
    </main>
  );
}

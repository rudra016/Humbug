import { Suspense } from "react";
import { notFound } from "next/navigation";
import { BackLink } from "@/components/back-link";
import { TranscriptViewer } from "@/components/transcript-viewer";
import { apiGet, type Me } from "@/lib/api";
import type { RunView } from "@/lib/run-types";
import { RetryRunButton } from "../../round-actions";
import { LiveTranscript } from "./live-transcript";
import { PageLoader } from "@/components/page-loader";

type PageProps = {
  params: Promise<{ slug: string; id: string }>;
  searchParams: Promise<{ round?: string }>;
};

export default function RunPage({ params, searchParams }: PageProps) {
  return (
    <Suspense fallback={<PageLoader label="Loading conversation…" />}>
      <RunBody params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function RunBody({ params, searchParams }: PageProps) {
  const { slug, id } = await params;
  const { round: roundId } = await searchParams;
  const [viewRes, meRes] = await Promise.all([
    apiGet<RunView>(`/v1/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(id)}`),
    apiGet<Me>("/v1/me"),
  ]);

  const backHref = roundId
    ? `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}`
    : `/dashboard/projects/${encodeURIComponent(slug)}`;
  const backLabel = roundId ? "Round" : "Project";

  if (!viewRes.ok) {
    if (viewRes.status === 404) notFound();
    return (
      <>
        <BackLink href={backHref} label={backLabel} />
        <p className="mt-6 text-sm text-fail" role="alert">
          {viewRes.error || "Couldn’t load this run."}
        </p>
      </>
    );
  }

  const view = viewRes.data;
  const role = meRes.ok ? meRes.data.workspace?.role : undefined;
  const canWrite = role === "owner" || role === "admin" || role === "member";
  const retryable =
    canWrite && (view.run.status === "failed" || view.run.status === "cancelled");

  const safeView: RunView = {
    ...view,
    run: {
      ...view.run,
      transcript: Array.isArray(view.run.transcript) ? view.run.transcript : [],
      error: view.run.error ?? null,
    },
    scores: Array.isArray(view.scores) ? view.scores : [],
  };

  const live =
    Boolean(roundId) &&
    (safeView.run.status === "queued" || safeView.run.status === "running");

  return (
    <>
      <BackLink href={backHref} label={backLabel} />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Run</h1>
      <p className="mt-2 text-sm text-ink-2">
        Transcript for <span className="text-ink">{safeView.run.persona.name}</span>
        <span className="text-ink-3"> · </span>
        repeat {safeView.run.repeat_index}
      </p>

      {retryable ? (
        <div className="mt-4">
          <RetryRunButton slug={slug} runId={safeView.run.id} />
        </div>
      ) : null}

      <div className="mt-8">
        {live && roundId ? (
          <LiveTranscript slug={slug} roundId={roundId} initial={safeView} />
        ) : (
          <TranscriptViewer view={safeView} projectSlug={slug} />
        )}
      </div>
    </>
  );
}

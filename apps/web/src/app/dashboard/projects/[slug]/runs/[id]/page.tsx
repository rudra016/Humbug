import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { TranscriptViewer } from "@/components/transcript-viewer";
import { apiGet, type Me } from "@/lib/api";
import type { RunView } from "@/lib/run-types";
import { RetryRunButton } from "../../round-actions";

type PageProps = { params: Promise<{ slug: string; id: string }> };

export default function RunPage({ params }: PageProps) {
  return (
    <Suspense fallback={<p className="text-ink-2">Loading run…</p>}>
      <RunBody params={params} />
    </Suspense>
  );
}

async function RunBody({ params }: PageProps) {
  const { slug, id } = await params;
  const [viewRes, meRes] = await Promise.all([
    apiGet<RunView>(`/v1/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(id)}`),
    apiGet<Me>("/v1/me"),
  ]);

  if (!viewRes.ok) {
    if (viewRes.status === 404) notFound();
    return (
      <>
        <BackLink slug={slug} />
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

  // Normalize transcript if API returns null
  const safeView: RunView = {
    ...view,
    run: {
      ...view.run,
      transcript: Array.isArray(view.run.transcript) ? view.run.transcript : [],
      error: view.run.error ?? null,
    },
    scores: Array.isArray(view.scores) ? view.scores : [],
  };

  return (
    <>
      <BackLink slug={slug} />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Run</h1>
      <p className="mt-2 text-sm text-ink-2">
        Transcript for{" "}
        <span className="text-ink">{safeView.run.persona.name}</span>
        <span className="text-ink-3"> · </span>
        repeat {safeView.run.repeat_index + 1}
      </p>

      {retryable ? (
        <div className="mt-4">
          <RetryRunButton slug={slug} runId={safeView.run.id} />
        </div>
      ) : null}

      <div className="mt-8 max-w-2xl">
        <TranscriptViewer view={safeView} />
      </div>
    </>
  );
}

function BackLink({ slug }: { slug: string }) {
  return (
    <Link
      href={`/dashboard/projects/${encodeURIComponent(slug)}`}
      className="text-sm text-ink-2 underline-offset-2 hover:underline"
    >
      ← Project
    </Link>
  );
}

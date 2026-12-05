import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import { StatusPill } from "@/components/status-pill";
import { apiGet, type Me } from "@/lib/api";
import type { RoundDetail, RunSummary } from "@/lib/round-types";
import { CancelRoundButton, RetryRunButton } from "../../round-actions";

type PageProps = { params: Promise<{ slug: string; id: string }> };

export default function RoundPage({ params }: PageProps) {
  return (
    <Suspense fallback={<p className="text-ink-2">Loading round…</p>}>
      <RoundBody params={params} />
    </Suspense>
  );
}

async function RoundBody({ params }: PageProps) {
  const { slug, id } = await params;
  const [roundRes, meRes] = await Promise.all([
    apiGet<RoundDetail>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}`,
    ),
    apiGet<Me>("/v1/me"),
  ]);

  if (!roundRes.ok) {
    if (roundRes.status === 404) notFound();
    return (
      <>
        <BackLink slug={slug} />
        <p className="mt-6 text-sm text-fail" role="alert">
          {roundRes.error || "Couldn’t load this round."}
        </p>
      </>
    );
  }

  const round = roundRes.data;
  const role = meRes.ok ? meRes.data.workspace?.role : undefined;
  const canWrite = role === "owner" || role === "admin" || role === "member";
  const active = round.status === "pending" || round.status === "running";

  return (
    <>
      <BackLink slug={slug} />
      <div className="mt-6 flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h1 className="font-display text-3xl font-semibold tracking-tight">
          {round.label || "Round"}
        </h1>
        <StatusPill status={round.status} />
      </div>
      <p className="mt-2 text-sm text-ink-2">
        <span className="tabular-nums">
          {round.counts.done}/{round.total} done
        </span>
        <span className="text-ink-3"> · </span>
        <span className="tabular-nums">
          {round.counts.running} running · {round.counts.queued} queued ·{" "}
          {round.counts.failed} failed · {round.counts.cancelled} cancelled
        </span>
      </p>
      <p className="mt-1 text-sm text-ink-3">
        Caller <span className="text-ink-2">{round.caller.family}</span>
        {round.caller.model ? (
          <>
            <span> · </span>
            <span className="font-mono text-ink-2">{round.caller.model}</span>
          </>
        ) : null}
        <span> · </span>
        {round.repeats} repeat{round.repeats === 1 ? "" : "s"} · max {round.max_turns} turns
      </p>

      {canWrite && active ? (
        <div className="mt-4">
          <CancelRoundButton slug={slug} roundId={round.id} />
        </div>
      ) : null}

      <RunsGrid slug={slug} runs={round.runs ?? []} canWrite={canWrite} />
    </>
  );
}

function RunsGrid({
  slug,
  runs,
  canWrite,
}: {
  slug: string;
  runs: RunSummary[];
  canWrite: boolean;
}) {
  if (runs.length === 0) {
    return <p className="mt-10 text-sm text-ink-3">No runs in this round.</p>;
  }

  return (
    <ul className="mt-10 grid gap-3 sm:grid-cols-2 lg:grid-cols-3" aria-label="Runs">
      {runs.map((run) => {
        const face = run.persona.face as PersonaId;
        const retryable =
          canWrite && (run.status === "failed" || run.status === "cancelled");
        return (
          <li key={run.id}>
            <div className="flex h-full flex-col rounded-card border border-line bg-card p-4 shadow-hairline">
              <Link
                href={`/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(run.id)}`}
                className="flex gap-3 hover:opacity-90"
              >
                <div className="shrink-0 rounded-[8px] bg-[#f4efe4] p-1">
                  <PersonaFace persona={face} size={40} aria-label={run.persona.name} />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="font-medium leading-snug text-ink">{run.persona.name}</p>
                  <p className="mt-0.5 text-[12px] text-ink-3">
                    Repeat {run.repeat_index + 1}
                    <span> · </span>
                    <span className="tabular-nums">{run.turns} turns</span>
                  </p>
                  <div className="mt-1.5">
                    <StatusPill status={run.status} />
                  </div>
                </div>
              </Link>
              {run.error ? (
                <p className="mt-2 text-[12px] text-fail">{run.error}</p>
              ) : null}
              {retryable ? (
                <div className="mt-3">
                  <RetryRunButton slug={slug} runId={run.id} />
                </div>
              ) : null}
            </div>
          </li>
        );
      })}
    </ul>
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

"use client";

import { useAuth } from "@clerk/nextjs";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useRef, useState, useTransition } from "react";
import Link from "next/link";
import { ArrowRight, RefreshCw } from "lucide-react";
import { ProviderIcon } from "@/components/provider-icon";
import { StatusPill } from "@/components/status-pill";
import {
  isTerminalRoundStatus,
  streamRoundEvents,
} from "@/lib/round-events";
import type { Issue } from "@/lib/issue-types";
import type {
  PersonaReport,
  Round,
  RoundDetail,
  RoundReport,
  RoundShare,
  RunSummary,
} from "@/lib/round-types";
import { rescoreRound } from "../../actions";
import { CancelRoundButton } from "../../round-actions";
import { RoundCompare } from "./round-compare";
import { RoundIssues } from "./round-issues";
import { RoundReportPanel } from "./round-report";
import { ShareRoundButton } from "./share-round-button";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

const PROVIDER_LABEL: Record<string, string> = {
  anthropic: "Anthropic",
  openai: "OpenAI",
  gemini: "Gemini",
  groq: "Groq",
};

export function LiveRound({
  slug,
  initial,
  initialReport,
  initialIssues,
  issuesError,
  canWrite,
  canRescore,
  initialShare = null,
}: {
  slug: string;
  initial: RoundDetail;
  initialReport: RoundReport | null;
  initialIssues: Issue[];
  issuesError?: string;
  canWrite: boolean;
  canRescore: boolean;
  initialShare?: RoundShare | null;
}) {
  const { getToken } = useAuth();
  const router = useRouter();
  const [round, setRound] = useState<Round>(initial);
  const [runs, setRuns] = useState<RunSummary[]>(initial.runs ?? []);
  const [report, setReport] = useState<RoundReport | null>(initialReport);
  const [streamNote, setStreamNote] = useState<string | null>(null);
  const [live, setLive] = useState(false);
  const [rescoreError, setRescoreError] = useState<string | null>(null);
  const [rescoring, startRescore] = useTransition();
  const finishedRef = useRef(isTerminalRoundStatus(initial.status));

  const mergeRound = useCallback((next: Round) => {
    setRound(next);
    setReport((prev) => (prev ? { ...prev, round: next } : prev));
    if (isTerminalRoundStatus(next.status)) {
      finishedRef.current = true;
    }
  }, []);

  const mergeRun = useCallback((next: RunSummary) => {
    setRuns((list) => {
      const i = list.findIndex((r) => r.id === next.id);
      if (i < 0) return [...list, next];
      const copy = list.slice();
      copy[i] = next;
      return copy;
    });
  }, []);

  const mergeScore = useCallback(
    (persona: PersonaReport) => {
      setReport((prev) => {
        if (!prev) {
          return {
            round,
            personas: [persona],
            errors: [],
          };
        }
        const i = prev.personas.findIndex((p) => p.persona.id === persona.persona.id);
        const personas =
          i < 0
            ? [...prev.personas, persona]
            : prev.personas.map((p, idx) => (idx === i ? persona : p));
        return { ...prev, personas };
      });
    },
    [round],
  );

  useEffect(() => {
    if (finishedRef.current) return;

    const ac = new AbortController();
    let cancelled = false;

    async function refetch() {
      const token = await getToken();
      if (!token || cancelled) return;
      const [roundRes, reportRes] = await Promise.all([
        fetch(
          `${API_URL}/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(initial.id)}`,
          {
            headers: { Authorization: `Bearer ${token}` },
            cache: "no-store",
            signal: ac.signal,
          },
        ),
        fetch(
          `${API_URL}/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(initial.id)}/report`,
          {
            headers: { Authorization: `Bearer ${token}` },
            cache: "no-store",
            signal: ac.signal,
          },
        ),
      ]);
      if (roundRes.ok) {
        const body = (await roundRes.json()) as RoundDetail;
        mergeRound(body);
        if (Array.isArray(body.runs)) setRuns(body.runs);
        if (isTerminalRoundStatus(body.status)) {
          finishedRef.current = true;
        }
      }
      if (reportRes.ok) {
        const body = (await reportRes.json()) as RoundReport;
        setReport(body);
      }
    }

    async function loop() {
      let unavailable = false;
      while (!cancelled && !finishedRef.current && !unavailable) {
        const token = await getToken();
        if (!token || cancelled) return;

        setLive(true);
        setStreamNote(null);
        const result = await streamRoundEvents(
          `${API_URL}/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(initial.id)}/events`,
          token,
          ac.signal,
          {
            onRound: mergeRound,
            onRun: mergeRun,
            onTurn: (ev) => {
              setRuns((list) =>
                list.map((r) =>
                  r.id === ev.run_id
                    ? { ...r, turns: Math.max(r.turns, ev.index + 1) }
                    : r,
                ),
              );
            },
            onScore: mergeScore,
            onEnd: (r) => {
              mergeRound(r);
              finishedRef.current = true;
              setLive(false);
            },
            onError: (message) => {
              setStreamNote(message);
              if (message.includes("aren’t available") || message.includes("404")) {
                unavailable = true;
              }
            },
          },
        );

        setLive(false);
        if (cancelled || finishedRef.current || result === "abort" || unavailable) return;
        try {
          await refetch();
        } catch {
          /* ignore */
        }
        if (finishedRef.current || cancelled) return;
        await new Promise((r) => setTimeout(r, 1000));
      }
    }

    void loop();
    return () => {
      cancelled = true;
      ac.abort();
    };
  }, [getToken, initial.id, mergeRound, mergeRun, mergeScore, slug]);

  const active = round.status === "pending" || round.status === "running";
  const displayReport: RoundReport = report ?? {
    round,
    personas: [],
    errors: [],
  };

  return (
    <>
      <div className="mt-6 flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h1 className="font-display text-3xl font-semibold tracking-tight">
              {round.label || "Round"}
            </h1>
            <StatusPill status={round.status} />
            {live ? <span className="text-[12px] text-ink-3">Live</span> : null}
          </div>

          <div className="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-ink-2">
            <ModelRef family={round.caller.family} model={round.caller.model} />
            {round.validator ? (
              <>
                <ArrowRight className="size-3.5 shrink-0 text-ink-3" aria-hidden />
                <ModelRef
                  family={round.validator.family}
                  model={round.validator.model}
                />
              </>
            ) : null}
            <span className="text-ink-3">·</span>
            <span className="tabular-nums">{progressLine(round, runs, report)}</span>
          </div>
          {round.recheck_of ? (
            <p className="mt-1.5 text-sm text-ink-3">
              Recheck of{" "}
              <Link
                href={`/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(round.recheck_of)}`}
                className="text-ink-2 hover:text-accent"
              >
                {round.recheck_of_label || "previous round"}
              </Link>
            </p>
          ) : null}
        </div>

        <div className="flex shrink-0 flex-wrap items-center gap-2">
          {canWrite && active ? (
            <CancelRoundButton slug={slug} roundId={round.id} />
          ) : null}
          {canRescore && round.status === "done" ? (
            <button
              type="button"
              disabled={rescoring}
              onClick={() => {
                startRescore(async () => {
                  const res = await rescoreRound(slug, round.id);
                  if (!res.ok) {
                    setRescoreError(res.error);
                    return;
                  }
                  setRescoreError(null);
                  finishedRef.current = false;
                  router.refresh();
                });
              }}
              className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
            >
              <RefreshCw
                className={`size-3.5 ${rescoring ? "animate-spin" : ""}`}
                aria-hidden
              />
              {rescoring ? "Rescoring…" : "Rescore"}
            </button>
          ) : null}
          {canWrite ? (
            <ShareRoundButton
              slug={slug}
              roundId={round.id}
              initial={initialShare}
            />
          ) : null}
        </div>
      </div>

      {streamNote ? (
        <p className="mt-3 text-sm text-ink-3" role="status">
          {streamNote}
        </p>
      ) : null}
      {rescoreError ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {rescoreError}
        </p>
      ) : null}

      <RoundReportPanel
        slug={slug}
        roundId={round.id}
        report={displayReport}
        runs={runs}
        canWrite={canWrite}
        roundStatus={round.status}
        hasValidator={Boolean(round.validator)}
      />

      <RoundIssues
        slug={slug}
        roundId={round.id}
        issues={initialIssues}
        loadError={issuesError}
        roundDone={isTerminalRoundStatus(round.status)}
        canWrite={canWrite}
        roundStatus={round.status}
        isRecheck={Boolean(round.recheck_of)}
        repeats={round.repeats}
      />

      {round.recheck_of ? (
        <RoundCompare
          slug={slug}
          roundId={round.id}
          beforeId={round.recheck_of}
          beforeLabel={round.recheck_of_label ?? null}
        />
      ) : null}
    </>
  );
}

/** What the round is doing, in words: conversations while they run, then
 * scoring, then how the runs came out. */
function progressLine(round: Round, runs: RunSummary[], report: RoundReport | null): string {
  const c = round.counts;
  const broken = [
    c.failed > 0 ? `${c.failed} failed` : null,
    c.cancelled > 0 ? `${c.cancelled} cancelled` : null,
  ].filter(Boolean);
  const tail = broken.length > 0 ? ` · ${broken.join(" · ")}` : "";
  const personas = new Set(runs.map((r) => r.persona.id)).size;
  const scored = report?.personas.filter((p) => p.scored).length ?? 0;
  const results = (report?.personas ?? []).flatMap((p) => p.run_results ?? []).filter((r) => r.result);
  const passed = results.filter((r) => r.result === "pass").length;

  switch (round.status) {
    case "pending":
    case "running":
      return `${c.done} of ${round.total} conversations done · ${c.running} talking · ${c.queued} queued${tail}`;
    case "scoring":
      return `Conversations done · ${scored} of ${personas} personas scored${tail}`;
    default:
      return results.length > 0
        ? `${passed} of ${results.length} runs passed${tail}`
        : `${c.done} of ${round.total} conversations done${tail}`;
  }
}

function ModelRef({ family, model }: { family: string; model?: string }) {
  return (
    <span className="inline-flex items-center gap-1.5">
      <ProviderIcon provider={family} className="size-3.5 shrink-0 text-ink-2" />
      <span>{PROVIDER_LABEL[family] ?? family}</span>
      {model ? <span className="font-mono text-[12px] text-ink-3">{model}</span> : null}
    </span>
  );
}

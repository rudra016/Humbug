"use client";

import Link from "next/link";
import { useAuth } from "@clerk/nextjs";
import { useCallback, useEffect, useRef, useState } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import { StatusPill } from "@/components/status-pill";
import {
  isTerminalRoundStatus,
  streamRoundEvents,
} from "@/lib/round-events";
import type {
  PersonaReport,
  Round,
  RoundDetail,
  RoundReport,
  RunSummary,
} from "@/lib/round-types";
import { CancelRoundButton, RetryRunButton } from "../../round-actions";
import { RoundReportPanel } from "./round-report";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export function LiveRound({
  slug,
  initial,
  initialReport,
  canWrite,
  canRescore,
}: {
  slug: string;
  initial: RoundDetail;
  initialReport: RoundReport | null;
  canWrite: boolean;
  canRescore: boolean;
}) {
  const { getToken } = useAuth();
  const [round, setRound] = useState<Round>(initial);
  const [runs, setRuns] = useState<RunSummary[]>(initial.runs ?? []);
  const [report, setReport] = useState<RoundReport | null>(initialReport);
  const [streamNote, setStreamNote] = useState<string | null>(null);
  const [live, setLive] = useState(false);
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

  const mergeScore = useCallback((persona: PersonaReport) => {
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
  }, [round]);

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
          { headers: { Authorization: `Bearer ${token}` }, cache: "no-store", signal: ac.signal },
        ),
        fetch(
          `${API_URL}/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(initial.id)}/report`,
          { headers: { Authorization: `Bearer ${token}` }, cache: "no-store", signal: ac.signal },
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
  const scoring = round.status === "scoring";

  return (
    <>
      <div className="mt-6 flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h1 className="font-display text-3xl font-semibold tracking-tight">
          {round.label || "Round"}
        </h1>
        <StatusPill status={round.status} />
        {live ? <span className="text-[12px] text-ink-3">Live</span> : null}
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
        {round.validator ? (
          <>
            <span> · </span>
            Validator <span className="text-ink-2">{round.validator.family}</span>
            {round.validator.model ? (
              <>
                <span> · </span>
                <span className="font-mono text-ink-2">{round.validator.model}</span>
              </>
            ) : null}
          </>
        ) : null}
        <span> · </span>
        {round.repeats} repeat{round.repeats === 1 ? "" : "s"} · max {round.max_turns} turns
      </p>

      {streamNote ? (
        <p className="mt-3 text-sm text-ink-3" role="status">
          {streamNote}
        </p>
      ) : null}

      {canWrite && active ? (
        <div className="mt-4">
          <CancelRoundButton slug={slug} roundId={round.id} />
        </div>
      ) : null}

      <div className="mt-10 grid gap-10 xl:grid-cols-[minmax(0,1fr)_minmax(20rem,28rem)] xl:items-start">
        <ul className="grid gap-3 sm:grid-cols-2" aria-label="Runs">
          {runs.map((run) => {
            const face = run.persona.face as PersonaId;
            const retryable =
              canWrite && (run.status === "failed" || run.status === "cancelled");
            return (
              <li key={run.id}>
                <div className="flex h-full flex-col rounded-card border border-line bg-card p-4 shadow-hairline">
                  <Link
                    href={`/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(run.id)}?round=${encodeURIComponent(round.id)}`}
                    className="flex items-start gap-3 hover:opacity-90"
                  >
                    <div className="flex size-10 shrink-0 self-start items-center justify-center overflow-hidden rounded-[8px] bg-[#f4efe4]">
                      <PersonaFace persona={face} size={40} aria-label={run.persona.name} />
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="font-medium leading-snug text-ink">{run.persona.name}</p>
                      <p className="mt-0.5 text-[12px] text-ink-3">
                        Repeat {run.repeat_index}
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

        {report ? (
          <div className="xl:sticky xl:top-6">
            <RoundReportPanel
              slug={slug}
              roundId={round.id}
              report={report}
              canRescore={canRescore}
              scoring={scoring}
            />
          </div>
        ) : null}
      </div>
    </>
  );
}

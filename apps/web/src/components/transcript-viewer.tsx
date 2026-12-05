"use client";

import { PersonaFace } from "@humbug/faces";
import type { RunView, Score, ScoreVerdict, ValidatorId } from "@/lib/run-types";

const VALIDATOR_LABEL: Record<ValidatorId, string> = {
  understanding: "Understanding",
  only_asked: "Only asked",
  same_actions: "Same actions",
  plain_language: "Plain language",
};

const STATUS_LABEL: Record<string, string> = {
  queued: "Queued",
  running: "Running",
  done: "Done",
  failed: "Failed",
  cancelled: "Cancelled",
};

export function TranscriptViewer({ view }: { view: RunView }) {
  const { run, scores } = view;
  const evidenceByTurn = indexEvidence(scores);

  return (
    <article className="overflow-hidden rounded-card border border-line bg-card p-5 shadow-hairline">
      <header>
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h2 className="font-display text-lg font-semibold tracking-tight">{run.persona.name}</h2>
          <StatusPill status={run.status} />
          <span className="font-mono text-[12px] text-ink-3">{run.id}</span>
          <span className="text-[12px] tabular-nums text-ink-3">repeat {run.repeat_index}</span>
        </div>

        <p className="mt-2 text-[13px] tabular-nums text-ink-3">
          tokens {run.input_tokens} / {run.output_tokens}
          <span className="text-ink-3"> · </span>
          cost {formatCost(run.cost_microusd)}
        </p>

        {run.status === "done" && scores.length > 0 ? (
          <ScoresRow scores={scores} />
        ) : null}

        {run.status === "running" ? (
          <p className="mt-3 text-sm text-ink-2">Run in progress. Scores appear when it finishes.</p>
        ) : null}

        {run.status === "failed" && run.error ? (
          <p className="mt-3 text-[13px] text-fail" role="alert">
            {run.error}
          </p>
        ) : null}
      </header>

      <ol className="mt-5 space-y-4">
        {run.transcript.length === 0 ? (
          <li className="rounded-card border border-dashed border-line px-4 py-6 text-center text-sm text-ink-3">
            No turns yet.
          </li>
        ) : (
          run.transcript.map((turn, i) => {
            const marks = evidenceByTurn.get(i) ?? [];
            const marked = marks.length > 0;
            return (
              <li
                key={`${run.id}-${i}`}
                className={`rounded-control px-1 py-1 ${marked ? "bg-accent-wash/50" : ""}`}
              >
                {turn.role === "persona" ? (
                  <div className="flex gap-3">
                    <div className="shrink-0 pt-0.5">
                      <PersonaFace
                        persona={run.persona.face}
                        size={40}
                        aria-label={run.persona.name}
                      />
                    </div>
                    <div className="min-w-0 flex-1">
                      <p className="text-[12px] font-medium text-ink-3">{run.persona.name}</p>
                      <p className="mt-0.5 text-sm leading-relaxed text-ink">{turn.text}</p>
                      <TurnMeta at={turn.at} />
                    </div>
                  </div>
                ) : (
                  <div className="min-w-0 pl-[52px]">
                    <p className="text-[12px] font-medium text-ink-3">Bot</p>
                    <p className="mt-0.5 text-sm leading-relaxed text-ink">{turn.text}</p>
                    <TurnMeta at={turn.at} latencyMs={turn.latency_ms} />
                  </div>
                )}

                {marks.map((s) =>
                  s.evidence.quote ? (
                    <blockquote
                      key={`${s.validator}-${i}`}
                      className="mt-2 border-l-2 border-line-strong pl-3 text-[13px] leading-snug text-ink-2"
                    >
                      <span className={`font-medium ${verdictClass(s.verdict)}`}>
                        {scoreLabel(s)}
                      </span>
                      <span className="text-ink-3"> · </span>“{s.evidence.quote}”
                    </blockquote>
                  ) : null,
                )}
              </li>
            );
          })
        )}
      </ol>
    </article>
  );
}

function ScoresRow({ scores }: { scores: Score[] }) {
  return (
    <ul className="mt-3 flex flex-wrap gap-1.5" aria-label="Scores">
      {scores.map((s) => (
        <li
          key={s.validator}
          title={s.reason}
          className="rounded-control bg-paper-sunk px-2 py-1 text-[12px] font-medium"
        >
          <span className="text-ink-3">{VALIDATOR_LABEL[s.validator]} </span>
          <span className={`tabular-nums ${verdictClass(s.verdict)}`}>{scoreLabel(s)}</span>
        </li>
      ))}
    </ul>
  );
}

function scoreLabel(s: Score): string {
  if (s.value != null) return String(s.value);
  if (s.verdict === "PASS") return "Pass";
  if (s.verdict === "FAIL") return "Fail";
  if (s.verdict === "SAME") return "Same";
  if (s.verdict === "DIFFERENT") return "Different";
  return "—";
}

function verdictClass(verdict: ScoreVerdict): string {
  if (verdict === "PASS" || verdict === "SAME") return "text-pass";
  if (verdict === "FAIL") return "text-fail";
  if (verdict === "DIFFERENT") return "text-warn";
  return "text-ink";
}

function StatusPill({ status }: { status: string }) {
  const tone =
    status === "done"
      ? "text-pass"
      : status === "failed"
        ? "text-fail"
        : status === "running"
          ? "text-warn"
          : "text-ink-2";
  return (
    <span className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${tone}`}>
      {STATUS_LABEL[status] ?? status}
    </span>
  );
}

function TurnMeta({ at, latencyMs }: { at: string; latencyMs?: number }) {
  return (
    <p className="mt-1 text-[12px] tabular-nums text-ink-3">
      {formatTime(at)}
      {latencyMs != null ? ` · ${latencyMs}ms` : null}
    </p>
  );
}

function formatTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  // Fixed UTC so SSR and client match (avoids hydration mismatch).
  return d.toISOString().slice(11, 19) + "Z";
}

function formatCost(microusd: number): string {
  if (microusd <= 0) return "$0";
  const usd = microusd / 1_000_000;
  if (usd < 0.01) return `$${usd.toFixed(4)}`;
  return `$${usd.toFixed(3)}`;
}

function indexEvidence(scores: Score[]): Map<number, Score[]> {
  const map = new Map<number, Score[]>();
  for (const s of scores) {
    const t = s.evidence.turn;
    if (t == null) continue;
    const list = map.get(t) ?? [];
    list.push(s);
    map.set(t, list);
  }
  return map;
}

"use client";

import Link from "next/link";
import { BotFace, PersonaFace } from "@humbug/faces";
import { StatusPill } from "@/components/status-pill";
import type {
  FindingSeverity,
  RunView,
  Score,
  ScoreFinding,
  ScoreVerdict,
  ValidatorId,
} from "@/lib/run-types";

/** Plain words only — no validator ids in the UI. */
const SCORE_LABEL: Record<ValidatorId, string> = {
  understanding: "Understanding",
  only_asked: "Only did what was asked",
  plain_language: "Plain language",
  same_actions: "Same actions",
};

const SCORE_ORDER: ValidatorId[] = [
  "understanding",
  "only_asked",
  "plain_language",
  "same_actions",
];

export function TranscriptViewer({
  view,
  projectSlug,
}: {
  view: RunView;
  /** When set, same-actions runs link to the other run pages. */
  projectSlug?: string;
}) {
  const { run, scores } = view;
  const scored = scores.length > 0;
  const findingsByTurn = indexFindings(scores, run.repeat_index);

  // Desktop: the conversation on the left at a readable width, run details and
  // scores in a sticky column on the right. Phones: details first, then the
  // conversation, one column.
  return (
    <div className="grid grid-cols-[minmax(0,1fr)] gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(18rem,24rem)] lg:items-start lg:gap-8">
      <aside
        aria-label="Run details"
        className="min-w-0 rounded-card border border-line bg-card p-5 shadow-hairline lg:sticky lg:top-6 lg:col-start-2 lg:row-start-1 lg:max-h-[calc(100dvh-3rem)] lg:overflow-y-auto"
      >
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h2 className="font-display text-lg font-semibold tracking-tight">{run.persona.name}</h2>
          <StatusPill status={run.status} />
          <span className="font-mono text-[12px] text-ink-3">{run.id}</span>
          <span className="text-[12px] tabular-nums text-ink-3">
            repeat {run.repeat_index}
          </span>
        </div>

        <p className="mt-2 text-[13px] tabular-nums text-ink-3">
          tokens {run.input_tokens} / {run.output_tokens}
          <span className="text-ink-3"> · </span>
          cost {formatCost(run.cost_microusd)}
        </p>

        {scored ? <ScoresBlock scores={scores} projectSlug={projectSlug} /> : null}

        {run.status === "failed" && run.error ? (
          <p className="mt-3 text-[13px] text-fail" role="alert">
            {run.error}
          </p>
        ) : null}
      </aside>

      <article
        aria-label="Conversation"
        className="min-w-0 overflow-hidden rounded-card border border-line bg-card p-5 shadow-hairline lg:col-start-1 lg:row-start-1"
      >
        <ol className="space-y-4">
          {run.transcript.length === 0 ? (
            <li className="rounded-card border border-dashed border-line px-4 py-6 text-center text-sm text-ink-3">
              No turns yet.
            </li>
          ) : (
            run.transcript.map((turn, i) => {
              const findings = findingsByTurn.get(i) ?? [];
              const marked = findings.length > 0;
              return (
                <li
                  id={`turn-${i}`}
                  key={`${run.id}-${i}`}
                  className={`scroll-mt-24 rounded-control px-1 py-1 ${marked ? "bg-accent-wash/50" : ""}`}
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
                    <div className="flex gap-3">
                      <div className="shrink-0 pt-0.5">
                        <BotFace size={40} />
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className="text-[12px] font-medium text-ink-3">Bot</p>
                        <p className="mt-0.5 text-sm leading-relaxed text-ink">{turn.text}</p>
                        <TurnMeta at={turn.at} latencyMs={turn.latency_ms} />
                      </div>
                    </div>
                  )}

                  {findings.length > 0 ? (
                    <ul className="mt-2 space-y-1.5 pl-[52px]" aria-label="Findings">
                      {findings.map((f, fi) => (
                        <li key={`${f.validator}-${i}-${fi}`}>
                          <FindingNote finding={f.finding} label={SCORE_LABEL[f.validator]} />
                        </li>
                      ))}
                    </ul>
                  ) : null}
                </li>
              );
            })
          )}
        </ol>
      </article>
    </div>
  );
}

function ScoresBlock({
  scores,
  projectSlug,
}: {
  scores: Score[];
  projectSlug?: string;
}) {
  const ordered = SCORE_ORDER.map((id) => scores.find((s) => s.validator === id)).filter(
    (s): s is Score => Boolean(s),
  );

  return (
    <ul className="mt-4 space-y-3" aria-label="Scores">
      {ordered.map((s) => (
        <li key={s.id} className="rounded-control bg-paper px-3 py-2.5">
          <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
            <span className="text-[13px] font-medium text-ink">{SCORE_LABEL[s.validator]}</span>
            <span className={`text-[13px] font-medium tabular-nums ${verdictClass(s.verdict)}`}>
              {scoreLabel(s)}
            </span>
          </div>
          <p className="mt-1 text-sm leading-relaxed text-ink-2">{s.reason}</p>

          {s.validator === "only_asked" && s.evidence.actions && s.evidence.actions.length > 0 ? (
            <div className="mt-2">
              <p className="text-[12px] font-medium text-ink-3">Actions</p>
              <ol className="mt-1 list-decimal space-y-0.5 pl-4 text-[13px] text-ink-2">
                {s.evidence.actions.map((a, i) => (
                  <li key={`${s.id}-a-${i}`}>{a}</li>
                ))}
              </ol>
            </div>
          ) : null}

          {s.validator === "same_actions" && s.evidence.runs && s.evidence.runs.length > 0 ? (
            <div className="mt-2">
              <p className="text-[12px] font-medium text-ink-3">By repeat</p>
              <ul className="mt-1.5 grid gap-2 sm:grid-cols-2 lg:grid-cols-1">
                {s.evidence.runs.map((r) => (
                  <li
                    key={r.run_id}
                    className="rounded-control border border-line bg-card px-2.5 py-2"
                  >
                    <p className="text-[12px] text-ink-3">
                      {projectSlug ? (
                        <Link
                          href={`/dashboard/projects/${encodeURIComponent(projectSlug)}/runs/${encodeURIComponent(r.run_id)}`}
                          className="underline-offset-2 hover:underline"
                        >
                          Repeat {r.repeat_index}
                        </Link>
                      ) : (
                        <>Repeat {r.repeat_index}</>
                      )}
                    </p>
                    {r.actions && r.actions.length > 0 ? (
                      <ol className="mt-1 list-decimal space-y-0.5 pl-4 text-[12px] text-ink-2">
                        {r.actions.map((a, i) => (
                          <li key={`${r.run_id}-${i}`}>{a}</li>
                        ))}
                      </ol>
                    ) : (
                      <p className="mt-1 text-[12px] text-ink-3">No actions listed.</p>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          ) : null}
        </li>
      ))}
    </ul>
  );
}

function FindingNote({
  finding,
  label,
}: {
  finding: ScoreFinding;
  label: string;
}) {
  return (
    <div className="border-l-2 border-line-strong pl-3 text-[13px] leading-snug text-ink-2">
      <div className="flex flex-wrap items-baseline gap-x-2">
        <span className="font-medium text-ink">{label}</span>
        <SeverityPill severity={finding.severity} />
      </div>
      <p className="mt-0.5">{finding.note}</p>
      {finding.quote ? (
        <p className="mt-0.5 text-[12px] text-ink-3">“{finding.quote}”</p>
      ) : null}
    </div>
  );
}

function SeverityPill({ severity }: { severity: FindingSeverity }) {
  const tone =
    severity === "high" ? "text-fail" : severity === "medium" ? "text-warn" : "text-ink-3";
  const word = severity === "high" ? "High" : severity === "medium" ? "Medium" : "Low";
  return (
    <span className={`rounded-control bg-paper-sunk px-1.5 py-0.5 text-[11px] font-medium ${tone}`}>
      {word}
    </span>
  );
}

function scoreLabel(s: Score): string {
  if (s.validator === "understanding" && s.value != null) return `${s.value}/5`;
  if (s.value != null) return String(s.value);
  if (s.verdict === "PASS") return "Pass";
  if (s.verdict === "FAIL") return "Fail";
  if (s.verdict === "SAME") return "Same";
  if (s.verdict === "DIFFERENT") return "Different";
  return "No score";
}

function verdictClass(verdict: ScoreVerdict): string {
  if (verdict === "PASS" || verdict === "SAME") return "text-pass";
  if (verdict === "FAIL") return "text-fail";
  if (verdict === "DIFFERENT") return "text-warn";
  return "text-ink";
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
  return d.toISOString().slice(11, 19) + "Z";
}

function formatCost(microusd: number): string {
  if (microusd <= 0) return "$0";
  const usd = microusd / 1_000_000;
  if (usd < 0.01) return `$${usd.toFixed(4)}`;
  return `$${usd.toFixed(3)}`;
}

type IndexedFinding = { validator: ValidatorId; finding: ScoreFinding };

/** Findings for this run's transcript indices. same_actions only when finding.run matches. */
function indexFindings(
  scores: Score[],
  repeatIndex: number,
): Map<number, IndexedFinding[]> {
  const map = new Map<number, IndexedFinding[]>();
  for (const s of scores) {
    const findings = s.evidence.findings;
    if (!findings?.length) continue;
    for (const f of findings) {
      if (f.turn == null) continue;
      if (s.validator === "same_actions" && f.run != null && f.run !== repeatIndex) {
        continue;
      }
      const list = map.get(f.turn) ?? [];
      list.push({ validator: s.validator, finding: f });
      map.set(f.turn, list);
    }
  }
  return map;
}

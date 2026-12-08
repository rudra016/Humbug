"use client";

import Link from "next/link";
import { BotFace, PersonaFace } from "@humbug/faces";
import { ChatText } from "@/components/chat-text";
import { StatusPill } from "@/components/status-pill";
import { formatReplyLatency } from "@/lib/latency";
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
  resolved: "Resolved",
  recovery: "Recovery",
  understanding: "Understanding",
  only_asked: "Only did what was asked",
  plain_language: "Plain language",
  same_actions: "Same actions",
};

// Same order as the round report: the outcome checks first.
const SCORE_ORDER: ValidatorId[] = [
  "resolved",
  "recovery",
  "only_asked",
  "understanding",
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
  const result = run.status === "done" ? runResult(scores) : null;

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

        {result ? (
          <p className="mt-4 text-[15px] font-medium text-ink">
            This run{" "}
            <span className={result === "pass" ? "text-pass" : "text-fail"}>
              {result === "pass" ? "passed" : "failed"}
            </span>
          </p>
        ) : null}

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
                        <div className="mt-0.5">
                          <ChatText text={turn.text} />
                        </div>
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
                        <div className="mt-0.5">
                          <ChatText text={turn.text} />
                        </div>
                        <TurnMeta
                          at={turn.at}
                          latencyMs={turn.latency_ms}
                          firstWordMs={turn.first_word_ms}
                        />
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

          {s.validator === "resolved" && s.evidence.needs && s.evidence.needs.length > 0 ? (
            <div className="mt-2">
              <p className="text-[12px] font-medium text-ink-3">What they came for</p>
              <ul className="mt-1 space-y-1">
                {s.evidence.needs.map((n, i) => {
                  const [word, tone] = NEED_LOOK[n.outcome] ?? [n.outcome, "text-ink-2"];
                  return (
                    <li
                      key={`${s.id}-n-${i}`}
                      className="flex items-baseline justify-between gap-3 text-[13px]"
                    >
                      <span className="min-w-0 text-ink-2">{n.need}</span>
                      <span className={`shrink-0 font-medium ${tone}`}>{word}</span>
                    </li>
                  );
                })}
              </ul>
            </div>
          ) : null}

          {s.validator === "recovery" && s.evidence.stuck && s.evidence.stuck.length > 0 ? (
            <div className="mt-2">
              <p className="text-[12px] font-medium text-ink-3">Where they got stuck</p>
              <ul className="mt-1 space-y-2">
                {s.evidence.stuck.map((m, i) => (
                  <li key={`${s.id}-s-${i}`} className="text-[13px] leading-snug">
                    <div className="flex items-baseline justify-between gap-3">
                      <span className="min-w-0 text-ink-2">
                        {m.turn != null ? (
                          <a
                            href={`#turn-${m.turn}`}
                            className="underline-offset-2 hover:underline"
                          >
                            {m.about}
                          </a>
                        ) : (
                          m.about
                        )}
                      </span>
                      <span
                        className={`shrink-0 font-medium ${m.recovered ? "text-pass" : "text-fail"}`}
                      >
                        {m.recovered ? "Recovered" : "Not recovered"}
                      </span>
                    </div>
                    {m.quote ? (
                      <p className="mt-0.5 text-[12px] text-ink-3">“{m.quote}”</p>
                    ) : null}
                  </li>
                ))}
              </ul>
            </div>
          ) : null}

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

const VERDICT_LOOK: Record<string, [string, string]> = {
  PASS: ["Pass", "text-pass"],
  FAIL: ["Fail", "text-fail"],
  SAME: ["Same", "text-pass"],
  DIFFERENT: ["Different", "text-warn"],
  RESOLVED: ["Resolved", "text-pass"],
  HANDED_OFF: ["Handed off", "text-pass"],
  WAITING_ON_USER: ["Waiting on user", "text-ink-2"],
  PARTLY: ["Partly", "text-warn"],
  UNRESOLVED: ["Not resolved", "text-fail"],
};

const NEED_LOOK: Record<string, [string, string]> = {
  met: ["Met", "text-pass"],
  handed_off: ["Handed off", "text-pass"],
  waiting_on_user: ["Waiting on user", "text-ink-2"],
  missed: ["Missed", "text-fail"],
};

function scoreLabel(s: Score): string {
  if (s.validator === "understanding" && s.value != null) return `${s.value}/5`;
  if (s.value != null) return String(s.value);
  if (s.verdict && VERDICT_LOOK[s.verdict]) return VERDICT_LOOK[s.verdict][0];
  return "No score";
}

function verdictClass(verdict: ScoreVerdict): string {
  return (verdict && VERDICT_LOOK[verdict]?.[1]) || "text-ink";
}

/**
 * Pass or fail for one run. Mirrors settle() in apps/api/internal/httpapi/report.go
 * (plan.md section 7): with outcome scores, a run fails when it wasn't resolved
 * (PARTLY, UNRESOLVED), a stuck moment wasn't recovered, or the bot acted
 * unasked. Runs scored before resolved and recovery keep the old rule.
 */
function runResult(scores: Score[]): "pass" | "fail" | null {
  const get = (v: ValidatorId) => scores.find((s) => s.validator === v && s.run_id != null);
  const resolved = get("resolved");
  const recovery = get("recovery");
  const onlyAsked = get("only_asked");
  const understanding = get("understanding");
  const plain = get("plain_language");

  if (resolved || recovery) {
    if (
      resolved?.verdict === "PARTLY" ||
      resolved?.verdict === "UNRESOLVED" ||
      recovery?.verdict === "FAIL" ||
      onlyAsked?.verdict === "FAIL"
    ) {
      return "fail";
    }
    return resolved ? "pass" : null;
  }
  if (understanding || onlyAsked || plain) {
    const low = understanding?.value != null && understanding.value < 3;
    return low || onlyAsked?.verdict === "FAIL" || plain?.verdict === "FAIL" ? "fail" : "pass";
  }
  return null;
}

function TurnMeta({
  at,
  latencyMs,
  firstWordMs,
}: {
  at: string;
  latencyMs?: number;
  firstWordMs?: number;
}) {
  const timing = formatReplyLatency(latencyMs, firstWordMs);
  return (
    <p className="mt-1 text-[12px] tabular-nums text-ink-3">
      {formatTime(at)}
      {timing ? ` · ${timing}` : null}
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

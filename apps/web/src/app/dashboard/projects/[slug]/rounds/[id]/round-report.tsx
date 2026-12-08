"use client";

import Link from "next/link";
import { useState } from "react";
import { Check, CircleDashed, LoaderCircle, OctagonX, Pause, X } from "lucide-react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import { RetryRunButton } from "../../round-actions";
import type {
  PersonaReport,
  ReportError,
  ReportIssue,
  RoundReport,
  RunResult,
  RunSummary,
} from "@/lib/round-types";

const VALIDATOR_LABEL: Record<string, string> = {
  resolved: "Resolved",
  understanding: "Understanding",
  only_asked: "Only did what was asked",
  recovery: "Recovery",
  plain_language: "Plain language",
  same_actions: "Same actions",
};

type ScoreColumn = "resolved" | "recovery" | "only_asked" | "understanding" | "same_actions" | "plain_language";

/** The score columns: by outcome (plan.md section 7), or the old set for
 * rounds scored before it. */
const OUTCOME_COLUMNS: ScoreColumn[] = ["resolved", "recovery", "only_asked", "understanding", "same_actions"];
const OLD_COLUMNS: ScoreColumn[] = ["understanding", "only_asked", "same_actions", "plain_language"];

const COLUMN: Record<ScoreColumn, { label: string; hint: string }> = {
  resolved: { label: "Resolved", hint: "Did the user leave with what they came for, or a proper hand-off? Shows the persona’s worst run." },
  recovery: { label: "Recovery", hint: "When the user got lost, did the bot’s next reply get them unstuck? Fails if any run didn’t." },
  only_asked: { label: "Only asked", hint: "Did the bot only do what it was asked? Fails if any run acted unasked." },
  understanding: { label: "Understanding", hint: "How well the bot understood the user, 1 to 5. The lowest run." },
  same_actions: { label: "Same actions", hint: "Did the runs take the same actions?" },
  plain_language: { label: "Plain language", hint: "Old rule: did the bot avoid words this user wouldn’t know?" },
};

export function RoundReportPanel({
  slug,
  roundId,
  report,
  runs,
  canWrite,
  roundStatus,
  hasValidator,
  /** Override run links (shared report pages). Default: dashboard run URL. */
  runHref,
}: {
  slug: string;
  roundId: string;
  report: RoundReport;
  runs: RunSummary[];
  canWrite: boolean;
  /** The round's status: decides whether an unscored persona is still being scored. */
  roundStatus: string;
  hasValidator: boolean;
  runHref?: (runId: string, turn?: number | null) => string;
}) {
  const linkFor = runHref
    ? runHref
    : (runId: string, turn?: number | null) => {
        const base = `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(runId)}?round=${encodeURIComponent(roundId)}`;
        return turn != null ? `${base}#turn-${turn}` : base;
      };
  const rows = buildRows(report, runs);
  const active = ["pending", "running", "scoring"].includes(roundStatus);
  const anyScored = rows.some((r) => r.report?.scored);
  const old =
    report.personas.some((p) => p.plain_language != null) &&
    !report.personas.some((p) => p.resolved != null || p.recovery != null);
  const columns = old ? OLD_COLUMNS : OUTCOME_COLUMNS;

  return (
    <section className="mt-8" aria-label="Round report">
      {report.errors.length > 0 ? (
        <ValidatorErrors errors={report.errors} />
      ) : null}

      {rows.length === 0 ? (
        <p className="mt-2 text-sm text-ink-3">
          {active ? "Waiting for the first persona…" : "No personas in this round yet."}
        </p>
      ) : (
        <div className="overflow-x-auto rounded-card border border-line bg-card shadow-hairline">
          <table className="w-full min-w-[48rem] text-left text-sm">
            <thead className="bg-paper-sunk text-[12px] text-ink-3">
              <tr>
                <th className="px-4 py-2.5 font-medium">Persona</th>
                <th className="px-4 py-2.5 font-medium">Runs</th>
                {columns.map((c) => (
                  <th key={c} className="px-4 py-2.5 font-medium" title={COLUMN[c].hint}>
                    {COLUMN[c].label}
                  </th>
                ))}
                <th className="px-4 py-2.5 font-medium">Issues</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <PersonaTableRow
                  key={row.persona.id}
                  slug={slug}
                  roundId={roundId}
                  row={row}
                  canWrite={canWrite}
                  stage={personaStage(row, roundStatus, hasValidator)}
                  columns={columns}
                  old={old}
                  errors={report.errors.filter((e) => e.persona_id === row.persona.id)}
                  runHref={linkFor}
                />
              ))}
            </tbody>
          </table>
        </div>
      )}
      {anyScored ? (
        <p className="mt-3 max-w-[80ch] text-[12px] text-ink-3">
          {old
            ? "Scored under the old rule: a run failed on understanding below 3 or any failed check. Rescore to judge it by outcome. "
            : "A run passes when the user got what they came for or a proper hand-off, the bot got them unstuck whenever they were lost, and it did nothing unasked. Understanding and same actions are quality signals. "}
          A persona&rsquo;s scores show its worst run; hover a run for its own.
        </p>
      ) : null}
    </section>
  );
}

/** Where a persona is: its runs are still talking, they're being scored,
 * it's scored, none of its runs finished, or it won't be scored. */
type Stage = "talking" | "scoring" | "scored" | "no_runs" | "unscored";

function personaStage(row: TableRow, roundStatus: string, hasValidator: boolean): Stage {
  if (row.report?.scored) return "scored";
  const active = ["pending", "running", "scoring"].includes(roundStatus);
  if (row.runs.length === 0) return active ? "talking" : "unscored";
  if (row.runs.some((r) => r.status === "queued" || r.status === "running")) return "talking";
  if (!row.runs.some((r) => r.status === "done")) return "no_runs";
  return hasValidator && active ? "scoring" : "unscored";
}

type TableRow = {
  persona: PersonaReport["persona"];
  report: PersonaReport | null;
  runs: RunSummary[];
};

function buildRows(report: RoundReport, runs: RunSummary[]): TableRow[] {
  const byPersona = new Map<string, RunSummary[]>();
  for (const run of runs) {
    const list = byPersona.get(run.persona.id) ?? [];
    list.push(run);
    byPersona.set(run.persona.id, list);
  }
  for (const list of byPersona.values()) {
    list.sort((a, b) => a.repeat_index - b.repeat_index);
  }

  // The report's personas in its order, then any persona that so far only
  // has runs.
  const rows: TableRow[] = report.personas.map((p) => ({
    persona: p.persona,
    report: p,
    runs: byPersona.get(p.persona.id) ?? [],
  }));
  const listed = new Set(rows.map((r) => r.persona.id));
  for (const [id, personaRuns] of byPersona) {
    if (listed.has(id)) continue;
    const sample = personaRuns[0]!;
    rows.push({
      persona: {
        id,
        archetype: sample.persona.archetype,
        name: sample.persona.name,
        face: Number(sample.persona.face),
      },
      report: null,
      runs: personaRuns,
    });
  }
  return rows;
}

function PersonaTableRow({
  slug,
  roundId,
  row,
  canWrite,
  stage,
  errors,
  columns,
  old,
  runHref,
}: {
  slug: string;
  roundId: string;
  row: TableRow;
  canWrite: boolean;
  stage: Stage;
  errors: ReportError[];
  columns: ScoreColumn[];
  old: boolean;
  runHref: (runId: string, turn?: number | null) => string;
}) {
  const [issuesOpen, setIssuesOpen] = useState(false);
  const face = row.persona.face as PersonaId;
  const scored = stage === "scored";
  const issues = row.report?.issues ?? [];
  const issuesId = `issues-${row.persona.id}`;
  const results = new Map((row.report?.run_results ?? []).map((r) => [r.run_id, r]));
  const done = row.runs.filter((r) => r.status === "done").length;
  const judged = [...results.values()].filter((r) => r.result !== null);
  const passed = judged.filter((r) => r.result === "pass").length;
  const whyMissing = (validator: string) => {
    const e = errors.find((x) => x.validator === validator);
    return e ? `Couldn’t be scored: ${e.error}` : "Not scored";
  };

  return (
    <>
      <tr className="border-t border-line align-top">
        <td className="px-4 py-3">
          <div className="flex items-center gap-2">
            <div className="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-[6px] bg-[#f4efe4]">
              <PersonaFace persona={face} size={40} aria-label={row.persona.name} />
            </div>
            <div className="min-w-0">
              <p className="font-medium text-ink">{row.persona.name}</p>
              <p className="text-[12px] tabular-nums text-ink-3">
                {stage === "talking"
                  ? `Talking · ${done} of ${row.runs.length} runs done`
                  : stage === "scoring"
                    ? `Scoring ${done} run${done === 1 ? "" : "s"}`
                    : stage === "scored"
                      ? judged.length > 0
                        ? `${passed} of ${judged.length} runs passed`
                        : "Scored"
                      : stage === "no_runs"
                        ? "No run finished"
                        : "Not scored"}
              </p>
            </div>
          </div>
        </td>
        <td className="px-4 py-3">
          <div className="flex flex-wrap gap-1.5">
            {row.runs.length === 0 ? (
              <span className="text-ink-3">No runs</span>
            ) : (
              row.runs.map((run) => (
                <RunChip
                  key={run.id}
                  slug={slug}
                  run={run}
                  result={results.get(run.id)}
                  scoring={stage === "scoring"}
                  canWrite={canWrite}
                  href={runHref(run.id)}
                />
              ))
            )}
          </div>
        </td>
        {scored ? (
          columns.map((c) => (
            <td key={c} className="px-4 py-3 tabular-nums">
              {c === "understanding" ? (
                row.report?.understanding != null ? (
                  // Under the outcome rule understanding is a quality signal: amber, not a fail.
                  <span className={row.report.understanding < 3 ? (old ? "text-fail" : "text-warn") : "text-ink"}>
                    {row.report.understanding}/5
                  </span>
                ) : (
                  <Missing why={whyMissing(c)} />
                )
              ) : (
                <VerdictCell value={row.report?.[c]} why={whyMissing(c)} />
              )}
            </td>
          ))
        ) : (
          <td colSpan={columns.length} className="px-4 py-3 text-ink-3">
            {stage === "scoring" ? (
              <span className="inline-flex items-center gap-1.5">
                <LoaderCircle className="size-3.5 animate-spin" aria-hidden />
                Scoring…
              </span>
            ) : stage === "talking" ? (
              "Scored when its runs finish"
            ) : stage === "no_runs" ? (
              "Nothing to score: no run finished"
            ) : errors.length > 0 ? (
              `Couldn’t be scored: ${errors[0]!.error}`
            ) : (
              "Not scored"
            )}
          </td>
        )}
        <td className="px-4 py-3">
          {!scored ? null : issues.length === 0 ? (
            <span className="text-ink-3">None</span>
          ) : (
            <button
              type="button"
              aria-expanded={issuesOpen}
              aria-controls={issuesId}
              onClick={() => setIssuesOpen((v) => !v)}
              className="text-[13px] text-ink-2 underline-offset-2 hover:text-ink hover:underline"
            >
              {issues.length} issue{issues.length === 1 ? "" : "s"}
              <span className="ml-1 text-ink-3">{issuesOpen ? "Hide" : "Show"}</span>
            </button>
          )}
        </td>
      </tr>
      {issuesOpen && issues.length > 0 ? (
        <tr className="border-t border-line bg-paper-sunk" id={issuesId}>
          <td colSpan={columns.length + 3} className="px-4 py-3.5">
            <p className="text-[12px] font-medium text-ink-3">
              Issues for {row.persona.name}
            </p>
            <ul
              className="mt-2.5 grid gap-2 sm:grid-cols-2"
              aria-label={`Issues for ${row.persona.name}`}
            >
              {issues.map((issue, i) => (
                <IssueItem
                  key={`${issue.run_id}-${issue.validator}-${i}`}
                  issue={issue}
                  href={
                    issue.run_id != null
                      ? runHref(issue.run_id, issue.turn)
                      : null
                  }
                />
              ))}
            </ul>
          </td>
        </tr>
      ) : null}
    </>
  );
}

const VERDICT_WORD: Record<string, string> = { PASS: "Pass", FAIL: "Fail" };
const SEVERITY_WORD: Record<string, string> = { high: "High", medium: "Medium", low: "Low" };

/** What a run's chip says: its conversation while that's going or broke,
 * then its own scored result. */
function runOutcome(
  run: RunSummary,
  result: RunResult | undefined,
  scoring: boolean,
): { word: string; tone: string; Icon: typeof Check; spin?: boolean; detail: string } {
  switch (run.status) {
    case "queued":
      return { word: "Queued", tone: "text-ink-2", Icon: CircleDashed, detail: "Waiting to start" };
    case "running":
      return { word: "Talking", tone: "text-warn", Icon: LoaderCircle, spin: true, detail: `${run.turns} turns so far` };
    case "failed":
      return { word: "Failed", tone: "text-fail", Icon: OctagonX, detail: run.error ?? "The conversation failed" };
    case "cancelled":
      return { word: "Cancelled", tone: "text-ink-2", Icon: Pause, detail: "Cancelled" };
  }
  if (result?.result) {
    const parts = [
      result.resolved ? VERDICT_LOOK[result.resolved]?.[0] : null,
      result.recovery ? `Recovery: ${VERDICT_WORD[result.recovery]}` : null,
      result.only_asked ? `Only asked: ${VERDICT_WORD[result.only_asked]}` : null,
      result.understanding != null ? `Understanding ${result.understanding}/5` : null,
      result.plain_language ? `Plain language: ${VERDICT_WORD[result.plain_language]}` : null,
      result.worst ? `Worst issue: ${SEVERITY_WORD[result.worst]}` : "No issues",
      result.errors > 0 ? `${result.errors} check${result.errors === 1 ? "" : "s"} couldn’t run` : null,
    ].filter(Boolean);
    return result.result === "pass"
      ? { word: "Pass", tone: "text-pass", Icon: Check, detail: parts.join(" · ") }
      : { word: "Fail", tone: "text-fail", Icon: X, detail: parts.join(" · ") };
  }
  if (scoring) {
    return { word: "Talked", tone: "text-ink-2", Icon: CircleDashed, detail: `Talked for ${run.turns} turns; being scored` };
  }
  return {
    word: "Talked",
    tone: "text-ink-2",
    Icon: CircleDashed,
    detail: result && result.errors > 0 ? "Its checks couldn’t run" : `Talked for ${run.turns} turns; not scored`,
  };
}

function RunChip({
  slug,
  run,
  result,
  scoring,
  canWrite,
  href,
}: {
  slug: string;
  run: RunSummary;
  result: RunResult | undefined;
  scoring: boolean;
  canWrite: boolean;
  href: string;
}) {
  const retryable =
    canWrite && (run.status === "failed" || run.status === "cancelled");
  const o = runOutcome(run, result, scoring);
  return (
    <div className="inline-flex flex-col gap-1">
      <Link
        href={href}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-2 py-1 hover:border-line-strong"
        title={`Run ${run.repeat_index}: ${o.detail}`}
      >
        <span className="text-[11px] tabular-nums text-ink-3">R{run.repeat_index}</span>
        <span className={`inline-flex items-center gap-1 text-[12px] font-medium ${o.tone}`}>
          <o.Icon className={`size-3 shrink-0 ${o.spin ? "animate-spin" : ""}`} aria-hidden />
          {o.word}
        </span>
      </Link>
      {retryable ? <RetryRunButton slug={slug} runId={run.id} /> : null}
    </div>
  );
}

/** A score that's missing from a scored persona: why, on hover. */
function Missing({ why }: { why: string }) {
  return (
    <span className="text-ink-3" title={why}>
      n/a<span className="sr-only"> {why}</span>
    </span>
  );
}

// same_actions: "Yes" when the runs did the same things.
const VERDICT_LOOK: Record<string, [string, string]> = {
  PASS: ["Pass", "text-pass"],
  FAIL: ["Fail", "text-fail"],
  SAME: ["Yes", "text-pass"],
  DIFFERENT: ["No", "text-warn"],
  RESOLVED: ["Resolved", "text-pass"],
  HANDED_OFF: ["Handed off", "text-pass"],
  WAITING_ON_USER: ["Waiting on user", "text-ink-2"],
  PARTLY: ["Partly", "text-warn"],
  UNRESOLVED: ["Not resolved", "text-fail"],
};

function VerdictCell({ value, why }: { value: string | number | null | undefined; why: string }) {
  if (value == null || value === "") return <Missing why={why} />;
  const [label, tone] = VERDICT_LOOK[String(value)] ?? [String(value), "text-ink"];
  return <span className={`font-medium ${tone}`}>{label}</span>;
}

function IssueItem({
  issue,
  href,
}: {
  issue: ReportIssue;
  href: string | null;
}) {
  return (
    <li className="min-w-0 rounded-control border border-line bg-card px-3 py-2.5 text-[12px] leading-snug shadow-hairline">
      <div className="flex flex-wrap items-baseline gap-x-1.5 gap-y-0.5">
        <SeverityPill severity={issue.severity} />
        <span className="text-ink-3">
          {issue.repeat_index != null ? (
            <>
              R{issue.repeat_index}
              <span> · </span>
            </>
          ) : null}
          {VALIDATOR_LABEL[issue.validator] ?? issue.validator}
        </span>
        {href ? (
          <Link
            href={href}
            className="ml-auto text-ink-3 underline-offset-2 hover:underline"
          >
            {issue.turn != null ? `Turn ${issue.turn + 1}` : "Open run"}
          </Link>
        ) : null}
      </div>
      <p className="mt-1.5 text-[13px] text-ink-2">{issue.note}</p>
      {issue.quote ? (
        <p className="mt-1 border-l-2 border-line pl-2 text-ink-3">“{issue.quote}”</p>
      ) : null}
    </li>
  );
}

function ValidatorErrors({ errors }: { errors: ReportError[] }) {
  const [open, setOpen] = useState(false);
  return (
    <div className="mb-4 text-sm text-ink-2">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        className="text-fail underline-offset-2 hover:underline"
      >
        {errors.length} validator error{errors.length === 1 ? "" : "s"}
        <span className="ml-1 text-ink-3">{open ? "Hide" : "Show"}</span>
      </button>
      {open ? (
        <ul className="mt-2 space-y-1.5" aria-label="Validator errors">
          {errors.map((e, i) => (
            <li key={`${e.validator}-${i}`} className="text-sm text-fail">
              {VALIDATOR_LABEL[e.validator] ?? e.validator}
              <span className="text-ink-2">: {e.error}</span>
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  );
}

function SeverityPill({ severity }: { severity: ReportIssue["severity"] }) {
  const tone =
    severity === "high" ? "text-fail" : severity === "medium" ? "text-warn" : "text-ink-3";
  const word = severity === "high" ? "High" : severity === "medium" ? "Medium" : "Low";
  return (
    <span className={`rounded-control bg-paper px-1.5 py-0.5 text-[11px] font-medium ${tone}`}>
      {word}
    </span>
  );
}

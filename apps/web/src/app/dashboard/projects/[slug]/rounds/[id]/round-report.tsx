"use client";

import Link from "next/link";
import { useState } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import { StatusPill } from "@/components/status-pill";
import { RetryRunButton } from "../../round-actions";
import type {
  PersonaReport,
  ReportError,
  ReportIssue,
  RoundReport,
  RunSummary,
} from "@/lib/round-types";

const VALIDATOR_LABEL: Record<string, string> = {
  understanding: "Understanding",
  only_asked: "Only did what was asked",
  plain_language: "Plain language",
  same_actions: "Same actions",
};

export function RoundReportPanel({
  slug,
  roundId,
  report,
  runs,
  canWrite,
  scoring,
}: {
  slug: string;
  roundId: string;
  report: RoundReport;
  runs: RunSummary[];
  canWrite: boolean;
  scoring: boolean;
}) {
  const rows = buildRows(report, runs);

  return (
    <section className="mt-8" aria-label="Round report">
      {report.errors.length > 0 ? (
        <ValidatorErrors errors={report.errors} />
      ) : null}

      {rows.length === 0 ? (
        <p className="mt-2 text-sm text-ink-3">
          {scoring ? "Waiting for the first persona…" : "No personas in this round yet."}
        </p>
      ) : (
        <div className="overflow-x-auto rounded-card border border-line bg-card shadow-hairline">
          <table className="w-full min-w-[44rem] text-left text-sm">
            <thead className="bg-paper-sunk text-[12px] text-ink-3">
              <tr>
                <th className="px-4 py-2.5 font-medium">Persona</th>
                <th className="px-4 py-2.5 font-medium">Runs</th>
                <th className="px-4 py-2.5 font-medium">Understanding</th>
                <th className="px-4 py-2.5 font-medium">Only asked</th>
                <th className="px-4 py-2.5 font-medium">Same actions</th>
                <th className="px-4 py-2.5 font-medium">Plain language</th>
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
                />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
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

  if (report.personas.length > 0) {
    return report.personas.map((p) => ({
      persona: p.persona,
      report: p,
      runs: byPersona.get(p.persona.id) ?? [],
    }));
  }

  return [...byPersona.entries()].map(([id, personaRuns]) => {
    const sample = personaRuns[0]!;
    return {
      persona: {
        id,
        archetype: sample.persona.archetype,
        name: sample.persona.name,
        face: Number(sample.persona.face),
      },
      report: null,
      runs: personaRuns,
    };
  });
}

function PersonaTableRow({
  slug,
  roundId,
  row,
  canWrite,
}: {
  slug: string;
  roundId: string;
  row: TableRow;
  canWrite: boolean;
}) {
  const [issuesOpen, setIssuesOpen] = useState(false);
  const face = row.persona.face as PersonaId;
  const scored = row.report?.scored ?? false;
  const issues = row.report?.issues ?? [];
  const issuesId = `issues-${row.persona.id}`;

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
              <p className="text-[12px] text-ink-3">
                {scored ? "Scored" : row.report ? "Scoring…" : "Running"}
                {row.report ? (
                  <>
                    <span> · </span>
                    <span className="tabular-nums">
                      {row.report.done}/{row.report.runs} done
                    </span>
                  </>
                ) : null}
              </p>
            </div>
          </div>
        </td>
        <td className="px-4 py-3">
          <div className="flex flex-wrap gap-1.5">
            {row.runs.length === 0 ? (
              <span className="text-ink-3">—</span>
            ) : (
              row.runs.map((run) => (
                <RunChip
                  key={run.id}
                  slug={slug}
                  roundId={roundId}
                  run={run}
                  canWrite={canWrite}
                />
              ))
            )}
          </div>
        </td>
        <td className="px-4 py-3 tabular-nums">
          {scored && row.report?.understanding != null ? (
            <span className={row.report.understanding < 3 ? "text-fail" : "text-ink"}>
              {row.report.understanding}/5
            </span>
          ) : (
            <span className="text-ink-3">—</span>
          )}
        </td>
        <td className="px-4 py-3">
          <VerdictCell value={scored ? row.report?.only_asked : null} />
        </td>
        <td className="px-4 py-3">
          <VerdictCell value={scored ? row.report?.same_actions : null} />
        </td>
        <td className="px-4 py-3">
          <VerdictCell value={scored ? row.report?.plain_language : null} />
        </td>
        <td className="px-4 py-3">
          {issues.length === 0 ? (
            <span className="text-ink-3">—</span>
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
          <td colSpan={7} className="px-4 py-3.5">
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
                  slug={slug}
                  roundId={roundId}
                  issue={issue}
                />
              ))}
            </ul>
          </td>
        </tr>
      ) : null}
    </>
  );
}

function RunChip({
  slug,
  roundId,
  run,
  canWrite,
}: {
  slug: string;
  roundId: string;
  run: RunSummary;
  canWrite: boolean;
}) {
  const retryable =
    canWrite && (run.status === "failed" || run.status === "cancelled");
  return (
    <div className="inline-flex flex-col gap-1">
      <Link
        href={`/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(run.id)}?round=${encodeURIComponent(roundId)}`}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-2 py-1 hover:border-line-strong"
        title={run.error ?? `Repeat ${run.repeat_index}`}
      >
        <span className="text-[11px] tabular-nums text-ink-3">R{run.repeat_index}</span>
        <StatusPill status={run.status} />
      </Link>
      {retryable ? <RetryRunButton slug={slug} runId={run.id} /> : null}
    </div>
  );
}

function VerdictCell({ value }: { value: string | null | undefined }) {
  if (!value) return <span className="text-ink-3">—</span>;
  const tone =
    value === "PASS" || value === "SAME"
      ? "text-pass"
      : value === "FAIL"
        ? "text-fail"
        : value === "DIFFERENT"
          ? "text-warn"
          : "text-ink";
  const label =
    value === "PASS"
      ? "Pass"
      : value === "FAIL"
        ? "Fail"
        : value === "SAME"
          ? "Same"
          : value === "DIFFERENT"
            ? "Different"
            : value;
  return <span className={`font-medium ${tone}`}>{label}</span>;
}

function IssueItem({
  slug,
  roundId,
  issue,
}: {
  slug: string;
  roundId: string;
  issue: ReportIssue;
}) {
  const href =
    issue.run_id != null
      ? issue.turn != null
        ? `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(issue.run_id)}?round=${encodeURIComponent(roundId)}#turn-${issue.turn}`
        : `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(issue.run_id)}?round=${encodeURIComponent(roundId)}`
      : null;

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
              <span className="text-ink-2"> — {e.error}</span>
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

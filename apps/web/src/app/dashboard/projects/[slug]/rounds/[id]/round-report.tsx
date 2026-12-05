"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { RefreshCw } from "lucide-react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import type { PersonaReport, ReportIssue, RoundReport } from "@/lib/round-types";
import { rescoreRound } from "../../actions";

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
  canRescore,
  scoring,
}: {
  slug: string;
  roundId: string;
  report: RoundReport;
  canRescore: boolean;
  scoring: boolean;
}) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [error, setError] = useState<string | null>(null);

  const issues = report.personas
    .flatMap((p) =>
      p.issues.map((issue) => ({ ...issue, personaName: p.persona.name })),
    )
    .sort((a, b) => severityRank(a.severity) - severityRank(b.severity));

  return (
    <section className="mt-0" aria-label="Round report">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <div>
          <h2 className="font-display text-xl font-semibold tracking-tight">Report</h2>
          <p className="mt-1 text-sm text-ink-2">
            {scoring
              ? "Scoring in progress — personas fill in as validators finish."
              : "How each persona scored across its runs."}
          </p>
        </div>
        {canRescore && report.round.status === "done" ? (
          <button
            type="button"
            disabled={pending}
            onClick={() => {
              startTransition(async () => {
                const res = await rescoreRound(slug, roundId);
                if (!res.ok) {
                  setError(res.error);
                  return;
                }
                setError(null);
                router.refresh();
              });
            }}
            className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
          >
            <RefreshCw className={`size-3.5 ${pending ? "animate-spin" : ""}`} aria-hidden />
            {pending ? "Rescoring…" : "Rescore"}
          </button>
        ) : null}
      </div>

      {error ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}

      {report.errors.length > 0 ? (
        <ul className="mt-4 space-y-1.5" aria-label="Validator errors">
          {report.errors.map((e, i) => (
            <li key={`${e.validator}-${i}`} className="text-sm text-fail">
              {VALIDATOR_LABEL[e.validator] ?? e.validator}
              {e.run_id != null ? (
                <span className="font-mono text-[12px] text-ink-3"> · {e.run_id}</span>
              ) : null}
              <span className="text-ink-2"> — {e.error}</span>
            </li>
          ))}
        </ul>
      ) : null}

      {report.personas.length === 0 ? (
        <p className="mt-6 text-sm text-ink-3">
          {scoring ? "Waiting for the first persona to finish scoring…" : "No report yet."}
        </p>
      ) : (
        <div className="mt-6 overflow-x-auto">
          <table className="w-full min-w-[36rem] text-left text-sm">
            <thead>
              <tr className="text-[12px] text-ink-3">
                <th className="pb-2 pr-3 font-medium">Persona</th>
                <th className="pb-2 pr-3 font-medium">Understanding</th>
                <th className="pb-2 pr-3 font-medium">Only did what was asked</th>
                <th className="pb-2 pr-3 font-medium">Same actions</th>
                <th className="pb-2 font-medium">Plain language</th>
              </tr>
            </thead>
            <tbody>
              {report.personas.map((row) => (
                <PersonaRow key={row.persona.id} row={row} />
              ))}
            </tbody>
          </table>
        </div>
      )}

      {issues.length > 0 ? (
        <div className="mt-8">
          <h3 className="text-[15px] font-medium text-ink">Issues</h3>
          <ul className="mt-3 space-y-3">
            {issues.map((issue, i) => (
              <IssueRow
                key={`${issue.run_id}-${issue.validator}-${i}`}
                slug={slug}
                roundId={roundId}
                issue={issue}
                personaName={issue.personaName}
              />
            ))}
          </ul>
        </div>
      ) : null}
    </section>
  );
}

function PersonaRow({ row }: { row: PersonaReport }) {
  const face = row.persona.face as PersonaId;
  return (
    <tr className="border-t border-line align-top">
      <td className="py-3 pr-3">
        <div className="flex items-center gap-2">
          <div className="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-[6px] bg-[#f4efe4]">
            <PersonaFace persona={face} size={40} aria-label={row.persona.name} />
          </div>
          <div>
            <p className="font-medium text-ink">{row.persona.name}</p>
            <p className="text-[12px] text-ink-3">
              {row.scored ? "Scored" : "Not scored yet"}
              <span> · </span>
              <span className="tabular-nums">
                {row.done}/{row.runs} done
              </span>
            </p>
          </div>
        </div>
      </td>
      <td className="py-3 pr-3 tabular-nums">
        {row.scored && row.understanding != null ? (
          <span className={row.understanding < 3 ? "text-fail" : "text-ink"}>
            {row.understanding}/5
          </span>
        ) : (
          <span className="text-ink-3">—</span>
        )}
      </td>
      <td className="py-3 pr-3">
        <VerdictCell value={row.scored ? row.only_asked : null} />
      </td>
      <td className="py-3 pr-3">
        <VerdictCell value={row.scored ? row.same_actions : null} />
      </td>
      <td className="py-3">
        <VerdictCell value={row.scored ? row.plain_language : null} />
      </td>
    </tr>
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

function IssueRow({
  slug,
  roundId,
  issue,
  personaName,
}: {
  slug: string;
  roundId: string;
  issue: ReportIssue;
  personaName: string;
}) {
  const hasRun = Boolean(issue.run_id);
  const href = hasRun
    ? issue.turn != null
      ? `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(issue.run_id!)}?round=${encodeURIComponent(roundId)}#turn-${issue.turn}`
      : `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(issue.run_id!)}?round=${encodeURIComponent(roundId)}`
    : null;

  return (
    <li className="rounded-control border border-line bg-card px-3 py-2.5 shadow-hairline">
      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
        <SeverityPill severity={issue.severity} />
        <span className="text-[13px] font-medium text-ink">{personaName}</span>
        <span className="text-[12px] text-ink-3">
          {issue.repeat_index != null ? (
            <>
              repeat {issue.repeat_index}
              <span> · </span>
            </>
          ) : null}
          {VALIDATOR_LABEL[issue.validator] ?? issue.validator}
        </span>
      </div>
      <p className="mt-1 text-sm text-ink-2">{issue.note}</p>
      {issue.quote ? (
        <p className="mt-0.5 text-[12px] text-ink-3">“{issue.quote}”</p>
      ) : null}
      {href ? (
        <Link
          href={href}
          className="mt-1.5 inline-block text-[12px] text-ink-3 underline-offset-2 hover:underline"
        >
          {issue.turn != null ? `Open turn ${issue.turn + 1}` : "Open run"}
        </Link>
      ) : null}
    </li>
  );
}

function SeverityPill({ severity }: { severity: ReportIssue["severity"] }) {
  const tone =
    severity === "high" ? "text-fail" : severity === "medium" ? "text-warn" : "text-ink-3";
  const word = severity === "high" ? "High" : severity === "medium" ? "Medium" : "Low";
  return (
    <span className={`rounded-control bg-paper-sunk px-1.5 py-0.5 text-[11px] font-medium ${tone}`}>
      {word}
    </span>
  );
}

function severityRank(s: ReportIssue["severity"]): number {
  if (s === "high") return 0;
  if (s === "medium") return 1;
  return 2;
}

"use client";

import Link from "next/link";
import { useEffect, useState, useTransition } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import {
  causeLabel,
  changeLabel,
  severityLabel,
  type Compare,
  type CompareChange,
  type CompareIssue,
  type ComparePersona,
  type CompareSide,
} from "@/lib/issue-types";
import { getCompare } from "../../actions";

/** Issue groups in reading order: wins first, then attention, then noise. */
const ISSUE_GROUPS: readonly CompareChange[] = [
  "fixed",
  "not_confirmed",
  "still_there",
  "new",
  "not_rechecked",
];

export function RoundCompare({
  slug,
  roundId,
  beforeLabel,
  beforeId,
}: {
  slug: string;
  roundId: string;
  beforeLabel: string | null;
  beforeId: string;
}) {
  const [compare, setCompare] = useState<Compare | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    let cancelled = false;
    startTransition(async () => {
      const res = await getCompare(slug, roundId);
      if (cancelled) return;
      if (!res.ok) {
        setError(res.error);
        setCompare(null);
        return;
      }
      setError(null);
      setCompare(res.compare);
    });
    return () => {
      cancelled = true;
    };
  }, [slug, roundId]);

  const beforeHref = `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(beforeId)}`;
  const issuesHref = `/dashboard/projects/${encodeURIComponent(slug)}?section=issues`;

  return (
    <section className="mt-10" aria-label="Before and after">
      <h2 className="font-display text-xl font-semibold tracking-tight">
        Before and after
      </h2>
      <p className="mt-2 text-sm text-ink-2">
        Compared with{" "}
        <Link href={beforeHref} className="text-ink hover:text-accent">
          {beforeLabel || "the previous round"}
        </Link>
        .
      </p>

      {pending && !compare ? (
        <p className="mt-4 text-sm text-ink-3">Loading comparison…</p>
      ) : null}

      {error ? (
        <p className="mt-4 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}

      {compare ? (
        <>
          <p className="mt-4 text-[15px] leading-relaxed text-ink">
            {verdictSentence(compare.summary)}
          </p>

          {compare.issues.length > 0 ? (
            <div className="mt-6 space-y-8">
              {ISSUE_GROUPS.map((change) => {
                const items = compare.issues.filter((i) => i.change === change);
                if (items.length === 0) return null;
                return (
                  <IssueGroup
                    key={change}
                    change={change}
                    issues={items}
                    issuesHref={issuesHref}
                  />
                );
              })}
            </div>
          ) : (
            <p className="mt-6 text-sm text-ink-3">No issues to compare.</p>
          )}

          {compare.personas.length > 0 ? (
            <div className="mt-10">
              <h3 className="text-[15px] font-medium text-ink">Personas</h3>
              <p className="mt-1 text-sm text-ink-2">
                How each persona scored before and after.
              </p>
              <ul className="mt-4 space-y-2" aria-label="Persona before and after">
                {compare.personas.map((row) => (
                  <PersonaCompareRow key={row.persona.id} row={row} />
                ))}
              </ul>
            </div>
          ) : null}
        </>
      ) : null}
    </section>
  );
}

function IssueGroup({
  change,
  issues,
  issuesHref,
}: {
  change: CompareChange;
  issues: CompareIssue[];
  issuesHref: string;
}) {
  const tone =
    change === "fixed"
      ? "text-pass"
      : change === "still_there"
        ? "text-warn"
        : change === "new"
          ? "text-fail"
          : "text-ink-2";

  return (
    <div>
      <h3 className={`text-[15px] font-medium ${tone}`}>
        {changeLabel(change)}
        <span className="ml-2 tabular-nums font-normal text-ink-3">
          {issues.length}
        </span>
      </h3>
      <ul className="mt-3 space-y-2" aria-label={changeLabel(change)}>
        {issues.map((issue) => (
          <li
            key={issue.id}
            className="rounded-card border border-line bg-card px-4 py-3 shadow-hairline"
          >
            <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
              <span
                className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${
                  issue.severity === "high"
                    ? "text-fail"
                    : issue.severity === "medium"
                      ? "text-warn"
                      : "text-ink-2"
                }`}
              >
                {severityLabel(issue.severity)}
              </span>
              <Link
                href={issuesHref}
                className="font-medium text-ink hover:text-accent"
              >
                {issue.title}
              </Link>
            </div>

            {issue.runs ? (
              <p className="mt-2 text-sm tabular-nums text-ink">
                <span className="text-ink-3">Runs </span>
                {issue.runs.before_hits} of {issue.runs.before_runs}
                <span className="text-ink-3"> → </span>
                {issue.runs.after_hits} of {issue.runs.after_runs}
              </p>
            ) : (
              <p className="mt-2 text-sm tabular-nums text-ink-2">
                <span className="text-ink-3">Quotes </span>
                {issue.before_count}
                <span className="text-ink-3"> → </span>
                {issue.after_count}
              </p>
            )}

            {issue.note ? (
              <p className="mt-1.5 text-[13px] leading-relaxed text-ink-2">
                {issue.note}
              </p>
            ) : null}

            <p className="mt-1.5 text-[13px] text-ink-3">
              Likely cause: {causeLabel(issue.cause)}
            </p>
          </li>
        ))}
      </ul>
    </div>
  );
}

function PersonaCompareRow({ row }: { row: ComparePersona }) {
  return (
    <li className="rounded-card border border-line bg-card px-4 py-3 shadow-hairline">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <span className="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-[5px] bg-[#f4efe4]">
          <span className="origin-center scale-[0.8]">
            <PersonaFace
              persona={row.persona.face as PersonaId}
              size={40}
              aria-label={row.persona.name}
            />
          </span>
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-medium text-ink">{row.persona.name}</span>
            {row.baseline ? (
              <span className="rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium text-ink-2">
                Baseline
              </span>
            ) : null}
          </div>
          <p className="mt-1 text-[13px] text-ink-2">
            <PersonaDelta before={row.before} after={row.after} />
          </p>
        </div>
      </div>
    </li>
  );
}

function PersonaDelta({
  before,
  after,
}: {
  before: CompareSide | null;
  after: CompareSide | null;
}) {
  if (before == null && after == null) {
    return <span className="text-ink-3">Not in either round</span>;
  }
  return (
    <>
      <SideSnippet side={before} />
      <span className="text-ink-3"> → </span>
      <SideSnippet side={after} />
    </>
  );
}

function SideSnippet({ side }: { side: CompareSide | null }) {
  if (side == null) return <span className="text-ink-3">Not run</span>;
  return (
    <>
      <ResultWord result={side.result} />
      <span className="text-ink-3"> · </span>
      <span className="tabular-nums">
        {side.passed}/{side.runs} passed
      </span>
      {side.findings > 0 ? (
        <>
          <span className="text-ink-3"> · </span>
          <span className="tabular-nums">
            {side.findings} {side.findings === 1 ? "finding" : "findings"}
          </span>
        </>
      ) : null}
    </>
  );
}

function ResultWord({ result }: { result: CompareSide["result"] }) {
  if (result == null) return <span className="text-ink-3">Not scored</span>;
  if (result === "pass") return <span className="text-pass">Pass</span>;
  if (result === "fail") return <span className="text-fail">Fail</span>;
  return <span className="text-warn">Mixed</span>;
}

/** One sentence that answers “did the fix work?” from the summary counts. */
function verdictSentence(summary: Compare["summary"]): string {
  const { fixed, still_there, new: fresh, not_confirmed, not_rechecked } = summary;
  const total =
    fixed + still_there + fresh + not_confirmed + not_rechecked;

  if (total === 0) {
    return "Nothing to compare between these rounds.";
  }

  const wins: string[] = [];
  if (fixed > 0) {
    wins.push(fixed === 1 ? "1 issue looks fixed" : `${fixed} issues look fixed`);
  }

  const attention: string[] = [];
  if (not_confirmed > 0) {
    attention.push(
      not_confirmed === 1
        ? "1 still needs more runs to confirm"
        : `${not_confirmed} still need more runs to confirm`,
    );
  }
  if (still_there > 0) {
    attention.push(
      still_there === 1 ? "1 is still there" : `${still_there} are still there`,
    );
  }
  if (fresh > 0) {
    attention.push(fresh === 1 ? "1 is new" : `${fresh} are new`);
  }

  const quiet: string[] = [];
  if (not_rechecked > 0) {
    quiet.push(
      not_rechecked === 1
        ? "1 was not rechecked"
        : `${not_rechecked} were not rechecked`,
    );
  }

  if (wins.length === 0 && attention.length === 0) {
    return capitalize(joinParts(quiet)) + ".";
  }

  if (wins.length > 0 && attention.length === 0 && quiet.length === 0) {
    return capitalize(wins[0]) + ".";
  }

  if (wins.length > 0 && attention.length === 0) {
    return `${capitalize(wins[0])}; ${joinParts(quiet)}.`;
  }

  if (wins.length === 0) {
    const head = joinParts(attention);
    return quiet.length > 0
      ? `${capitalize(head)}; ${joinParts(quiet)}.`
      : `${capitalize(head)}.`;
  }

  const mid = joinParts(attention);
  return quiet.length > 0
    ? `${capitalize(wins[0])}; ${mid}; ${joinParts(quiet)}.`
    : `${capitalize(wins[0])}; ${mid}.`;
}

function joinParts(parts: string[]): string {
  if (parts.length === 0) return "";
  if (parts.length === 1) return parts[0];
  if (parts.length === 2) return `${parts[0]} and ${parts[1]}`;
  return `${parts.slice(0, -1).join(", ")}, and ${parts[parts.length - 1]}`;
}

function capitalize(s: string): string {
  if (!s) return s;
  return s.charAt(0).toUpperCase() + s.slice(1);
}

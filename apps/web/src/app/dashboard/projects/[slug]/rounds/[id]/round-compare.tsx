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
  type ComparePersona,
  type CompareSide,
} from "@/lib/issue-types";
import { getCompare } from "../../actions";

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
        .{" "}
        <Link href={issuesHref} className="text-ink hover:text-accent">
          Project issues
        </Link>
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
          <SummaryStrip summary={compare.summary} />

          {compare.issues.length > 0 ? (
            <div className="mt-6">
              <h3 className="text-[15px] font-medium text-ink">Issues</h3>
              <ul className="mt-3 space-y-2" aria-label="Issue changes">
                {compare.issues.map((issue) => (
                  <li key={issue.id}>
                    <Link
                      href={issuesHref}
                      className="block rounded-card border border-line bg-card px-4 py-3 shadow-hairline hover:border-line-strong"
                    >
                      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                        <ChangePill change={issue.change} />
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
                        <span className="font-medium text-ink">{issue.title}</span>
                      </div>
                      <p className="mt-1.5 text-[13px] text-ink-2">
                        Likely cause: {causeLabel(issue.cause)}
                        <span className="text-ink-3"> · </span>
                        <span className="tabular-nums">
                          {issue.before_count} → {issue.after_count} quotes
                        </span>
                        {issue.runs ? (
                          <>
                            <span className="text-ink-3"> · </span>
                            <span className="tabular-nums text-ink">
                              {issue.runs.before_hits} of {issue.runs.before_runs}
                              {" → "}
                              {issue.runs.after_hits} of {issue.runs.after_runs}
                            </span>
                          </>
                        ) : null}
                      </p>
                      {issue.note ? (
                        <p className="mt-1.5 text-[13px] leading-relaxed text-ink-2">
                          {issue.note}
                        </p>
                      ) : null}
                    </Link>
                  </li>
                ))}
              </ul>
            </div>
          ) : (
            <p className="mt-6 text-sm text-ink-3">No issues to compare.</p>
          )}

          {compare.personas.length > 0 ? (
            <div className="mt-8">
              <h3 className="text-[15px] font-medium text-ink">Personas</h3>
              <ul className="mt-3 space-y-2" aria-label="Persona before and after">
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

function SummaryStrip({
  summary,
}: {
  summary: Compare["summary"];
}) {
  const parts = (
    [
      { key: "fixed", n: summary.fixed, tone: "text-pass" },
      { key: "still_there", n: summary.still_there, tone: "text-warn" },
      { key: "new", n: summary.new, tone: "text-fail" },
      { key: "not_confirmed", n: summary.not_confirmed, tone: "text-ink-2" },
      { key: "not_rechecked", n: summary.not_rechecked, tone: "text-ink-3" },
    ] as const satisfies readonly { key: CompareChange; n: number; tone: string }[]
  ).filter((p) => p.n > 0);

  if (parts.length === 0) {
    return (
      <p className="mt-4 text-sm text-ink-3">Nothing changed between the rounds.</p>
    );
  }

  return (
    <ul className="mt-4 flex flex-wrap gap-x-4 gap-y-1 text-sm" aria-label="Summary">
      {parts.map((p) => (
        <li key={p.key} className={`tabular-nums ${p.tone}`}>
          <span className="font-medium">{p.n}</span> {changeLabel(p.key).toLowerCase()}
        </li>
      ))}
    </ul>
  );
}

function ChangePill({ change }: { change: string }) {
  // not_confirmed stays muted — it is not a win (hb-103 / hb-104).
  const tone =
    change === "fixed"
      ? "text-pass"
      : change === "still_there"
        ? "text-warn"
        : change === "new"
          ? "text-fail"
          : "text-ink-2";
  return (
    <span
      className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${tone}`}
    >
      {changeLabel(change)}
    </span>
  );
}

function PersonaCompareRow({ row }: { row: ComparePersona }) {
  return (
    <li className="rounded-card border border-line bg-card px-4 py-3 shadow-hairline">
      <div className="flex flex-wrap items-center gap-2">
        <span className="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-[5px] bg-[#f4efe4]">
          <span className="origin-center scale-[0.8]">
            <PersonaFace
              persona={row.persona.face as PersonaId}
              size={40}
              aria-label={row.persona.name}
            />
          </span>
        </span>
        <span className="font-medium text-ink">{row.persona.name}</span>
        {row.baseline ? (
          <span className="rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium text-ink-2">
            Baseline
          </span>
        ) : null}
      </div>
      <dl className="mt-2 grid gap-2 sm:grid-cols-2 text-[13px]">
        <Side label="Before" side={row.before} />
        <Side label="After" side={row.after} />
      </dl>
    </li>
  );
}

function Side({ label, side }: { label: string; side: CompareSide | null }) {
  return (
    <div>
      <dt className="text-ink-3">{label}</dt>
      <dd className="mt-0.5 text-ink-2">
        {side == null ? (
          "Not in this round"
        ) : (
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
        )}
      </dd>
    </div>
  );
}

function ResultWord({ result }: { result: CompareSide["result"] }) {
  if (result == null) return <span className="text-ink-3">Not scored</span>;
  if (result === "pass") return <span className="text-pass">Pass</span>;
  if (result === "fail") return <span className="text-fail">Fail</span>;
  return <span className="text-warn">Mixed</span>;
}

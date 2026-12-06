"use client";

import Link from "next/link";
import {
  causeLabel,
  severityLabel,
  type Issue,
} from "@/lib/issue-types";
import { CopyBriefButton } from "../../copy-brief-button";
import { RecheckButton } from "./recheck-button";

export function RoundIssues({
  slug,
  roundId,
  issues,
  loadError,
  roundDone,
  canWrite = false,
  roundStatus = "",
  isRecheck = false,
  repeats = 3,
}: {
  slug: string;
  roundId: string;
  issues: Issue[];
  loadError?: string;
  /** Round finished scoring (done / failed / cancelled). */
  roundDone: boolean;
  canWrite?: boolean;
  roundStatus?: string;
  /** Rechecks show compare instead of starting another recheck here. */
  isRecheck?: boolean;
  /** Source round repeats; passed through to the recheck form default. */
  repeats?: number;
}) {
  const found = issues.filter((i) => i.in_round === "found");
  const fixed = issues.filter((i) => i.in_round === "fixed");
  const issuesHref = `/dashboard/projects/${encodeURIComponent(slug)}?section=issues`;

  if (!roundDone && issues.length === 0 && !loadError) {
    return null;
  }

  return (
    <section className="mt-10" aria-label="Issues from this round">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="font-display text-xl font-semibold tracking-tight">
            Issues
          </h2>
          <p className="mt-2 text-sm text-ink-2">
            What this round found or confirmed fixed.{" "}
            <Link href={issuesHref} className="text-ink hover:text-accent">
              All project issues
            </Link>
          </p>
        </div>
        {roundDone ? (
          <div className="flex flex-wrap items-start gap-2">
            <CopyBriefButton slug={slug} roundId={roundId} />
            {!isRecheck ? (
              <RecheckButton
                slug={slug}
                roundId={roundId}
                issues={issues}
                canWrite={canWrite}
                roundStatus={roundStatus}
                defaultRepeats={repeats}
              />
            ) : null}
          </div>
        ) : null}
      </div>

      {loadError ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {loadError}
        </p>
      ) : null}

      {!loadError && roundDone && found.length === 0 && fixed.length === 0 ? (
        <div className="mt-6 rounded-card border border-dashed border-line px-4 py-8 text-center">
          <p className="text-sm text-ink-3">
            Everything passed — no issues from this round.
          </p>
        </div>
      ) : null}

      {!loadError && !roundDone && issues.length === 0 ? (
        <p className="mt-4 text-sm text-ink-3">
          Issues appear after scoring finishes.
        </p>
      ) : null}

      {found.length > 0 ? (
        <IssueList
          title="Found"
          issues={found}
          slug={slug}
          className="mt-6"
        />
      ) : null}

      {fixed.length > 0 ? (
        <IssueList
          title="Confirmed fixed"
          issues={fixed}
          slug={slug}
          className="mt-6"
        />
      ) : null}
    </section>
  );
}

function IssueList({
  title,
  issues,
  slug,
  className,
}: {
  title: string;
  issues: Issue[];
  slug: string;
  className?: string;
}) {
  const issuesHref = `/dashboard/projects/${encodeURIComponent(slug)}?section=issues`;
  return (
    <div className={className}>
      <h3 className="text-[15px] font-medium text-ink">
        {title}
        <span className="ml-2 text-[13px] font-normal tabular-nums text-ink-3">
          {issues.length}
        </span>
      </h3>
      <ul className="mt-3 space-y-2" aria-label={title}>
        {issues.map((issue) => {
          const severityTone =
            issue.severity === "high"
              ? "text-fail"
              : issue.severity === "medium"
                ? "text-warn"
                : "text-ink-2";
          return (
            <li key={issue.id}>
              <Link
                href={issuesHref}
                className="block rounded-card border border-line bg-card px-4 py-3 shadow-hairline hover:border-line-strong"
              >
                <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
                  <span
                    className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${severityTone}`}
                  >
                    {severityLabel(issue.severity)}
                  </span>
                  <span className="font-medium text-ink">{issue.title}</span>
                </div>
                <p className="mt-1.5 text-[13px] text-ink-2">
                  Likely cause: {causeLabel(issue.cause)}
                  {issue.personas.length > 0 ? (
                    <>
                      <span className="text-ink-3"> · </span>
                      {issue.personas.map((p) => p.name).join(", ")}
                    </>
                  ) : null}
                </p>
              </Link>
            </li>
          );
        })}
      </ul>
    </div>
  );
}

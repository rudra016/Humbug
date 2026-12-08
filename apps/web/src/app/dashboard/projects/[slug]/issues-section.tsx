"use client";

import Link from "next/link";
import { useEffect, useRef, useState, useTransition } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import {
  causeLabel,
  severityLabel,
  type Issue,
  type IssueEvidence,
} from "@/lib/issue-types";
import { dismissIssue, getIssue, listIssues, reopenIssue } from "./actions";
import { CopyBriefButton } from "./copy-brief-button";
import { issuesProgress } from "./section-hints";
import { useShell } from "./project-shell";

export function IssuesSection({
  slug,
  initial,
  canWrite,
  loadError,
}: {
  slug: string;
  initial: Issue[];
  canWrite: boolean;
  loadError?: string;
}) {
  const { current, updateProgress } = useShell();
  const [issues, setIssues] = useState(initial);
  const [fetchError, setFetchError] = useState<string | undefined>(loadError);
  const [selected, setSelected] = useState<string | null>(null);

  // Soft nav from a round can reuse a cached project Flight payload (stale /
  // empty issues). Refetch whenever the Issues panel is shown (hb-143).
  const refetchGen = useRef(0);
  useEffect(() => {
    if (current !== "issues") return;
    const gen = ++refetchGen.current;
    let cancelled = false;
    void listIssues(slug).then((res) => {
      if (cancelled || gen !== refetchGen.current) return;
      if (!res.ok) {
        setFetchError(res.error);
        return;
      }
      setFetchError(undefined);
      setIssues(res.issues);
    });
    return () => {
      cancelled = true;
    };
  }, [current, slug]);

  // Keep the sidebar hint in sync when dismiss/reopen moves an issue.
  useEffect(() => {
    updateProgress(issuesProgress(issues));
  }, [issues, updateProgress]);

  const open = issues.filter((i) => i.status === "open");
  const fixed = issues.filter((i) => i.status === "fixed");
  const dismissed = issues.filter((i) => i.status === "dismissed");

  function replaceIssue(next: Issue) {
    setIssues((prev) => {
      const without = prev.filter((i) => i.id !== next.id);
      return sortIssues([...without, next]);
    });
  }

  return (
    <section>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="font-display text-xl font-semibold tracking-tight">
            Issues
          </h2>
          <p className="mt-2 text-sm text-ink-2">
            Problems rounds found in the bot, with a likely cause and the turns that
            show it.
          </p>
        </div>
        <CopyBriefButton slug={slug} />
      </div>

      {fetchError ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {fetchError}
        </p>
      ) : null}

      {!fetchError && issues.length === 0 ? (
        <div className="mt-6 rounded-card border border-dashed border-line px-4 py-10 text-center">
          <p className="text-sm text-ink-3">
            No issues yet. They appear after a scored round is triaged.
          </p>
        </div>
      ) : null}

      {open.length > 0 ? (
        <IssueGroup
          title="Open"
          issues={open}
          slug={slug}
          canWrite={canWrite}
          selected={selected}
          onSelect={setSelected}
          onReplaced={replaceIssue}
        />
      ) : null}

      {fixed.length > 0 ? (
        <IssueGroup
          title="Fixed"
          issues={fixed}
          slug={slug}
          canWrite={canWrite}
          selected={selected}
          onSelect={setSelected}
          onReplaced={replaceIssue}
          muted
        />
      ) : null}

      {dismissed.length > 0 ? (
        <IssueGroup
          title="Dismissed"
          issues={dismissed}
          slug={slug}
          canWrite={canWrite}
          selected={selected}
          onSelect={setSelected}
          onReplaced={replaceIssue}
          muted
        />
      ) : null}
    </section>
  );
}

function IssueGroup({
  title,
  issues,
  slug,
  canWrite,
  selected,
  onSelect,
  onReplaced,
  muted = false,
}: {
  title: string;
  issues: Issue[];
  slug: string;
  canWrite: boolean;
  selected: string | null;
  onSelect: (id: string | null) => void;
  onReplaced: (issue: Issue) => void;
  muted?: boolean;
}) {
  return (
    <div className={muted ? "mt-8" : "mt-6"}>
      <h3 className="text-[15px] font-medium text-ink">
        {title}
        <span className="ml-2 text-[13px] font-normal tabular-nums text-ink-3">
          {issues.length}
        </span>
      </h3>
      <ul className="mt-3 space-y-2" aria-label={`${title} issues`}>
        {issues.map((issue) => (
          <li key={issue.id}>
            <IssueCard
              issue={issue}
              slug={slug}
              canWrite={canWrite}
              open={selected === issue.id}
              onToggle={() => onSelect(selected === issue.id ? null : issue.id)}
              onReplaced={onReplaced}
            />
          </li>
        ))}
      </ul>
    </div>
  );
}

function IssueCard({
  issue,
  slug,
  canWrite,
  open,
  onToggle,
  onReplaced,
}: {
  issue: Issue;
  slug: string;
  canWrite: boolean;
  open: boolean;
  onToggle: () => void;
  onReplaced: (issue: Issue) => void;
}) {
  const [evidence, setEvidence] = useState<IssueEvidence[] | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [dismissing, setDismissing] = useState(false);
  const [reason, setReason] = useState("");
  const [actionError, setActionError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    if (!open || evidence !== null) return;
    let cancelled = false;
    startTransition(async () => {
      const res = await getIssue(slug, issue.id);
      if (cancelled) return;
      if (!res.ok) {
        setLoadError(res.error);
        return;
      }
      setEvidence(res.evidence);
    });
    return () => {
      cancelled = true;
    };
  }, [open, evidence, issue.id, slug]);

  function runDismiss() {
    if (!canWrite || pending) return;
    setActionError(null);
    startTransition(async () => {
      const res = await dismissIssue(slug, issue.id, reason);
      if (!res.ok) {
        setActionError(res.fields?.reason || res.error);
        return;
      }
      setEvidence(res.evidence);
      onReplaced(res.issue);
      setDismissing(false);
      setReason("");
    });
  }

  function runReopen() {
    if (!canWrite || pending) return;
    setActionError(null);
    startTransition(async () => {
      const res = await reopenIssue(slug, issue.id);
      if (!res.ok) {
        setActionError(res.error);
        return;
      }
      setEvidence(res.evidence);
      onReplaced(res.issue);
      setDismissing(false);
      setReason("");
    });
  }

  const severityTone =
    issue.severity === "high"
      ? "text-fail"
      : issue.severity === "medium"
        ? "text-warn"
        : "text-ink-2";

  return (
    <div className="rounded-card border border-line bg-card shadow-hairline">
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={open}
        className="flex w-full items-start gap-3 px-4 py-3 text-left hover:bg-paper-sunk/40"
      >
        <div className="min-w-0 flex-1">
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
            {issue.last_round_label ? (
              <>
                <span className="text-ink-3"> · </span>
                Last seen {issue.last_round_label}
              </>
            ) : null}
          </p>
          {issue.personas.length > 0 ? (
            <ul className="mt-2 flex flex-wrap items-center gap-2" aria-label="Personas hit">
              {issue.personas.map((p) => (
                <li key={p.id} className="flex items-center gap-1.5 text-[12px] text-ink-3">
                  <span className="flex size-7 shrink-0 items-center justify-center overflow-hidden rounded-[4px] bg-[#f4efe4]">
                    <span className="origin-center scale-[0.7]">
                      <PersonaFace
                        persona={p.face as PersonaId}
                        size={40}
                        aria-label={p.name}
                      />
                    </span>
                  </span>
                  {p.name}
                </li>
              ))}
            </ul>
          ) : null}
          {issue.status === "dismissed" && issue.dismissed_reason ? (
            <p className="mt-1.5 text-[12px] text-ink-3">
              Dismissed: {issue.dismissed_reason}
            </p>
          ) : null}
        </div>
        <span className="shrink-0 text-[12px] tabular-nums text-ink-3">
          {issue.evidence_count}{" "}
          {issue.evidence_count === 1 ? "quote" : "quotes"}
        </span>
      </button>

      {open ? (
        <div className="border-t border-line px-4 py-3">
          {issue.summary ? (
            <p className="text-sm leading-relaxed text-ink-2">{issue.summary}</p>
          ) : null}

          {loadError ? (
            <p className="mt-2 text-sm text-fail" role="alert">
              {loadError}
            </p>
          ) : null}

          {evidence === null && !loadError ? (
            <p className="mt-2 text-sm text-ink-3">Loading evidence…</p>
          ) : null}

          {evidence && evidence.length === 0 ? (
            <p className="mt-2 text-sm text-ink-3">No evidence quotes.</p>
          ) : null}

          {evidence && evidence.length > 0 ? (
            <ul className="mt-3 space-y-3" aria-label="Evidence">
              {evidence.map((ev) => (
                <EvidenceRow key={ev.id} slug={slug} evidence={ev} />
              ))}
            </ul>
          ) : null}

          {canWrite ? (
            <div className="mt-4 flex flex-wrap items-center gap-2">
              {issue.status === "open" && !dismissing ? (
                <button
                  type="button"
                  onClick={() => {
                    setDismissing(true);
                    setActionError(null);
                  }}
                  disabled={pending}
                  className="rounded-control border border-line bg-card px-3 py-1.5 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
                >
                  Dismiss
                </button>
              ) : null}
              {issue.status === "open" && dismissing ? (
                <div className="w-full max-w-lg space-y-2">
                  <label htmlFor={`dismiss-${issue.id}`} className="block text-sm font-medium text-ink">
                    Why dismiss?
                  </label>
                  <textarea
                    id={`dismiss-${issue.id}`}
                    value={reason}
                    onChange={(e) => setReason(e.target.value)}
                    rows={2}
                    maxLength={500}
                    disabled={pending}
                    placeholder="Test artifact, intended behaviour, …"
                    className="w-full resize-y rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
                  />
                  <div className="flex flex-wrap gap-2">
                    <button
                      type="button"
                      onClick={runDismiss}
                      disabled={pending || !reason.trim()}
                      className="rounded-control bg-accent px-3 py-1.5 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
                    >
                      {pending ? "Dismissing…" : "Confirm dismiss"}
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setDismissing(false);
                        setReason("");
                        setActionError(null);
                      }}
                      disabled={pending}
                      className="rounded-control px-3 py-1.5 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              ) : null}
              {issue.status === "fixed" || issue.status === "dismissed" ? (
                <button
                  type="button"
                  onClick={runReopen}
                  disabled={pending}
                  className="rounded-control border border-line bg-card px-3 py-1.5 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
                >
                  {pending ? "Reopening…" : "Reopen"}
                </button>
              ) : null}
            </div>
          ) : null}

          {actionError ? (
            <p className="mt-2 text-sm text-fail" role="alert">
              {actionError}
            </p>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function EvidenceRow({
  slug,
  evidence,
}: {
  slug: string;
  evidence: IssueEvidence;
}) {
  const turnHref =
    evidence.run_id != null && evidence.turn != null
      ? `/dashboard/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(evidence.run_id)}#turn-${evidence.turn}`
      : null;

  return (
    <li className="text-sm">
      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 text-[12px] text-ink-3">
        <span>{evidence.round_label}</span>
        <span>·</span>
        <span>{evidence.persona.name}</span>
        {evidence.turn != null ? (
          <>
            <span>·</span>
            <span className="tabular-nums">Turn {evidence.turn}</span>
          </>
        ) : null}
      </div>
      {turnHref ? (
        <Link
          href={turnHref}
          className="mt-1 block text-ink hover:text-accent"
        >
          <span className="text-ink-2">“</span>
          {evidence.quote}
          <span className="text-ink-2">”</span>
        </Link>
      ) : (
        <p className="mt-1 text-ink">
          <span className="text-ink-2">“</span>
          {evidence.quote}
          <span className="text-ink-2">”</span>
        </p>
      )}
      {evidence.note ? (
        <p className="mt-0.5 text-[13px] text-ink-3">{evidence.note}</p>
      ) : null}
    </li>
  );
}

/** Match API list order: open, fixed, dismissed; high first; then updated. */
function sortIssues(issues: Issue[]): Issue[] {
  const statusRank: Record<string, number> = { open: 0, fixed: 1, dismissed: 2 };
  const sevRank: Record<string, number> = { high: 0, medium: 1, low: 2 };
  return [...issues].sort((a, b) => {
    const s = (statusRank[a.status] ?? 9) - (statusRank[b.status] ?? 9);
    if (s !== 0) return s;
    const sev = (sevRank[a.severity] ?? 9) - (sevRank[b.severity] ?? 9);
    if (sev !== 0) return sev;
    return b.updated_at.localeCompare(a.updated_at);
  });
}

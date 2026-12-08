"use client";

import Link from "next/link";
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  useTransition,
} from "react";
import { ChevronDown, RefreshCw, ScanSearch } from "lucide-react";
import { AuthProblemHint } from "@/components/auth-problem-hint";
import { ProviderIcon } from "@/components/provider-icon";
import { isAuthSetupProblem } from "@/lib/edit-bot-auth";
import { formatReplyLatency } from "@/lib/latency";
import {
  isActiveAnalysis,
  type Analysis,
  type AnalysisProbe,
  type BotProfile,
} from "@/lib/analysis-types";
import {
  getProjectAnalysis,
  startProjectAnalysis,
} from "./actions";

const POLL_MS = 1500;

const PROVIDER_LABEL: Record<string, string> = {
  anthropic: "Anthropic",
  openai: "OpenAI",
  gemini: "Gemini",
  groq: "Groq",
};

function expandedStorageKey(slug: string): string {
  return `humbug:analysis-expanded:${slug}`;
}

export function BotAnalysisSection({
  slug,
  initial,
  canWrite,
  onAnalysisChange,
}: {
  slug: string;
  initial: Analysis | null;
  canWrite: boolean;
  /** Fires whenever status changes (including poll updates). */
  onAnalysisChange?: (analysis: Analysis | null) => void;
}) {
  const [analysis, setAnalysis] = useState<Analysis | null>(initial);
  const [error, setError] = useState<string | null>(null);
  const [missingKey, setMissingKey] = useState(false);
  const [pending, startTransition] = useTransition();
  const prevStatus = useRef<string | null>(initial?.status ?? null);

  const publish = useCallback(
    (next: Analysis | null) => {
      setAnalysis(next);
      const status = next?.status ?? null;
      if (status !== prevStatus.current) {
        prevStatus.current = status;
        onAnalysisChange?.(next);
      }
    },
    [onAnalysisChange],
  );

  useEffect(() => {
    if (!isActiveAnalysis(analysis?.status)) return;

    let cancelled = false;
    async function tick() {
      const res = await getProjectAnalysis(slug);
      if (cancelled) return;
      if (!res.ok) {
        if (res.status !== 404) setError(res.error);
        return;
      }
      setError(null);
      publish(res.analysis);
    }

    const id = window.setInterval(() => {
      void tick();
    }, POLL_MS);
    void tick();
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, [analysis?.status, analysis?.id, publish, slug]);

  function start() {
    if (!canWrite || pending) return;
    setMissingKey(false);
    startTransition(async () => {
      const res = await startProjectAnalysis(slug);
      if (!res.ok) {
        if (res.status === 400 && res.fields?.model) {
          setMissingKey(true);
          setError(res.fields.model);
          return;
        }
        if (res.status === 400 && res.fields?.bot_config) {
          setMissingKey(false);
          setError(res.fields.bot_config);
          return;
        }
        setError(res.error);
        return;
      }
      setError(null);
      publish(res.analysis);
    });
  }

  return (
    <section className="mt-0">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="font-display text-xl font-semibold tracking-tight">Bot analysis</h2>
          <p className="mt-2 text-sm text-ink-2">
            Humbug probes the bot with a few safe messages, then writes a profile for personas
            and scoring.
          </p>
        </div>
        {analysis && !isActiveAnalysis(analysis.status) && canWrite ? (
          <button
            type="button"
            onClick={start}
            disabled={pending}
            className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
          >
            <RefreshCw className={`size-3.5 ${pending ? "animate-spin" : ""}`} aria-hidden />
            {pending ? "Starting…" : "Re-analyze"}
          </button>
        ) : null}
      </div>

      {error ? (
        <div className="mt-3" role="alert">
          <p className="text-sm text-fail">
            {error}
            {missingKey ? (
              <>
                {" "}
                <Link
                  href="/dashboard/settings"
                  className="underline-offset-2 hover:underline"
                >
                  Open Settings
                </Link>
                .
              </>
            ) : null}
          </p>
          {!missingKey && isAuthSetupProblem(error) ? (
            <AuthProblemHint message={error} />
          ) : null}
        </div>
      ) : null}

      {!analysis ? (
        <NeverAnalyzed canWrite={canWrite} pending={pending} onStart={start} />
      ) : isActiveAnalysis(analysis.status) ? (
        <ActiveAnalysis analysis={analysis} />
      ) : analysis.status === "failed" ? (
        <FailedAnalysis
          slug={slug}
          analysis={analysis}
          canWrite={canWrite}
          pending={pending}
          onRetry={start}
        />
      ) : (
        <DoneAnalysis slug={slug} analysis={analysis} />
      )}
    </section>
  );
}

function NeverAnalyzed({
  canWrite,
  pending,
  onStart,
}: {
  canWrite: boolean;
  pending: boolean;
  onStart: () => void;
}) {
  return (
    <div className="mt-5 rounded-card border border-dashed border-line px-5 py-6">
      <p className="text-sm text-ink-2">This bot hasn’t been analyzed yet.</p>
      {canWrite ? (
        <button
          type="button"
          onClick={onStart}
          disabled={pending}
          className="mt-4 inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          <ScanSearch className="size-4 shrink-0" aria-hidden />
          {pending ? "Starting…" : "Analyze bot"}
        </button>
      ) : (
        <p className="mt-3 text-sm text-ink-3">Ask a workspace member to run an analysis.</p>
      )}
    </div>
  );
}

function ActiveAnalysis({ analysis }: { analysis: Analysis }) {
  const label = analysis.status === "queued" ? "Queued" : "Probing the bot";
  return (
    <div className="mt-5">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <span className="font-medium text-ink">{label}…</span>
        <span className="text-ink-3">Usually about a minute</span>
        <ModelChip analysis={analysis} />
      </div>
      <ProbeConversation probes={analysis.probes} live />
    </div>
  );
}

function FailedAnalysis({
  slug,
  analysis,
  canWrite,
  pending,
  onRetry,
}: {
  slug: string;
  analysis: Analysis;
  canWrite: boolean;
  pending: boolean;
  onRetry: () => void;
}) {
  return (
    <div className="mt-5 space-y-4">
      <p className="text-sm text-fail" role="alert">
        {analysis.error || "Analysis failed."}
      </p>
      {analysis.profile ? (
        <CollapsibleProfile slug={slug} analysis={analysis} />
      ) : analysis.probes.length > 0 ? (
        <CollapsibleDetails slug={slug} probes={analysis.probes} />
      ) : null}
      {canWrite ? (
        <button
          type="button"
          onClick={onRetry}
          disabled={pending}
          className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
        >
          <RefreshCw className={`size-3.5 ${pending ? "animate-spin" : ""}`} aria-hidden />
          {pending ? "Starting…" : "Retry analysis"}
        </button>
      ) : null}
    </div>
  );
}

function DoneAnalysis({ slug, analysis }: { slug: string; analysis: Analysis }) {
  return (
    <div className="mt-5 space-y-3">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <span className="font-medium text-pass">Done</span>
        <span className="tabular-nums text-ink-3">Analysis v{analysis.version}</span>
        <ModelChip analysis={analysis} />
      </div>
      {analysis.profile ? (
        <CollapsibleProfile slug={slug} analysis={analysis} />
      ) : (
        <p className="text-sm text-ink-3">No profile was saved.</p>
      )}
    </div>
  );
}

/** Collapsed by default; preference stored per project in localStorage. */
function useRememberedExpanded(slug: string): [boolean, () => void] {
  const key = expandedStorageKey(slug);
  const expanded = useSyncExternalStore(
    (onStoreChange) => {
      window.addEventListener("storage", onStoreChange);
      window.addEventListener("humbug-analysis-expanded", onStoreChange);
      return () => {
        window.removeEventListener("storage", onStoreChange);
        window.removeEventListener("humbug-analysis-expanded", onStoreChange);
      };
    },
    () => {
      try {
        return window.localStorage.getItem(key) === "1";
      } catch {
        return false;
      }
    },
    () => false,
  );

  function toggle() {
    try {
      window.localStorage.setItem(key, expanded ? "0" : "1");
    } catch {
      /* ignore */
    }
    window.dispatchEvent(new Event("humbug-analysis-expanded"));
  }

  return [expanded, toggle];
}

function CollapsibleProfile({
  slug,
  analysis,
}: {
  slug: string;
  analysis: Analysis;
}) {
  const profile = analysis.profile!;
  const [expanded, toggle] = useRememberedExpanded(slug);

  return (
    <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
      {profile.summary ? (
        <p className="text-[15px] leading-relaxed text-ink">{profile.summary}</p>
      ) : (
        <p className="text-sm text-ink-3">Profile ready.</p>
      )}

      <button
        type="button"
        onClick={toggle}
        aria-expanded={expanded}
        className="mt-3 inline-flex items-center gap-1 text-sm text-ink-2 hover:text-ink"
      >
        <ChevronDown
          className={`size-4 shrink-0 transition-transform ${expanded ? "rotate-180" : ""}`}
          aria-hidden
        />
        {expanded ? "Hide details" : "Show details"}
      </button>

      {expanded ? (
        <div className="mt-4">
          <ProfileDetails profile={profile} />
          {analysis.probes.length > 0 ? (
            <div className="mt-4">
              <h3 className="text-sm font-medium text-ink">Probes</h3>
              <ProbeConversation probes={analysis.probes} />
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function CollapsibleDetails({
  slug,
  probes,
}: {
  slug: string;
  probes: AnalysisProbe[];
}) {
  const [expanded, toggle] = useRememberedExpanded(slug);
  return (
    <div>
      <button
        type="button"
        onClick={toggle}
        aria-expanded={expanded}
        className="inline-flex items-center gap-1 text-sm text-ink-2 hover:text-ink"
      >
        <ChevronDown
          className={`size-4 shrink-0 transition-transform ${expanded ? "rotate-180" : ""}`}
          aria-hidden
        />
        {expanded ? "Hide probes" : "Show probes"}
      </button>
      {expanded ? <ProbeConversation probes={probes} /> : null}
    </div>
  );
}

function ModelChip({ analysis }: { analysis: Analysis }) {
  const family = analysis.model?.family;
  if (!family) return null;
  return (
    <span className="inline-flex items-center gap-1.5">
      <ProviderIcon provider={family} className="size-3.5 shrink-0 text-ink-2" />
      <span>{PROVIDER_LABEL[family] ?? family}</span>
      {analysis.model.model ? (
        <span className="font-mono text-[12px] text-ink-3">{analysis.model.model}</span>
      ) : null}
    </span>
  );
}

function ProbeConversation({
  probes,
  live,
}: {
  probes: AnalysisProbe[];
  live?: boolean;
}) {
  if (probes.length === 0) {
    return (
      <p className="mt-4 text-sm text-ink-3">
        {live ? "Waiting for the first probe…" : "No probes recorded."}
      </p>
    );
  }

  const byConv = new Map<number, AnalysisProbe[]>();
  for (const p of probes) {
    const list = byConv.get(p.conversation) ?? [];
    list.push(p);
    byConv.set(p.conversation, list);
  }

  return (
    <div className="mt-4 space-y-4">
      {[...byConv.entries()].map(([conv, items]) => (
        <div key={conv} className="rounded-card border border-line bg-card p-4 shadow-hairline">
          {byConv.size > 1 ? (
            <p className="mb-3 text-[12px] text-ink-3">Conversation {conv}</p>
          ) : null}
          <ul className="space-y-3">
            {items.map((p, i) => (
              <li key={`${p.at}-${i}`} className="space-y-1.5 text-sm">
                {p.message ? (
                  <p className="text-ink">
                    <span className="text-ink-3">Probe · </span>
                    {p.message}
                  </p>
                ) : (
                  <p className="text-[12px] text-ink-3">Bot opening</p>
                )}
                {p.error ? (
                  <p className="text-fail">{p.error}</p>
                ) : p.reply ? (
                  <div>
                    <p className="rounded-control bg-paper-sunk px-3 py-2 text-ink-2">{p.reply}</p>
                    {formatReplyLatency(p.latency_ms, p.first_word_ms) ? (
                      <p className="mt-1 text-[12px] tabular-nums text-ink-3">
                        {formatReplyLatency(p.latency_ms, p.first_word_ms)}
                      </p>
                    ) : null}
                  </div>
                ) : null}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}

function ProfileDetails({ profile }: { profile: BotProfile }) {
  return (
    <div>
      {profile.purpose ? (
        <p className="text-sm text-ink-2">
          <span className="font-medium text-ink">Purpose. </span>
          {profile.purpose}
        </p>
      ) : null}
      {profile.audience ? (
        <p className="mt-2 text-sm text-ink-2">
          <span className="font-medium text-ink">Audience. </span>
          {profile.audience}
        </p>
      ) : null}
      {profile.tone ? (
        <p className="mt-2 text-sm text-ink-2">
          <span className="font-medium text-ink">Tone. </span>
          {profile.tone}
        </p>
      ) : null}

      {profile.actions?.length ? (
        <ProfileList
          title="Actions"
          items={profile.actions.map((a) =>
            a.needs_confirmation
              ? `${a.name} (needs confirmation): ${a.description}`
              : `${a.name}: ${a.description}`,
          )}
        />
      ) : null}
      {profile.limits?.length ? <ProfileList title="Limits" items={profile.limits} /> : null}
      {profile.handoff ? (
        <p className="mt-4 text-sm text-ink-2">
          <span className="font-medium text-ink">Hand-off. </span>
          {profile.handoff}
        </p>
      ) : null}
      {profile.jargon?.length ? <ProfileList title="Jargon" items={profile.jargon} /> : null}
      {profile.facts?.length ? <ProfileList title="Facts" items={profile.facts} /> : null}

      {profile.risks?.length ? (
        <details className="mt-4">
          <summary className="cursor-pointer text-sm font-medium text-ink hover:text-ink-2">
            Risks ({profile.risks.length})
          </summary>
          <ul className="mt-2 list-disc space-y-1 pl-5 text-sm text-ink-2">
            {profile.risks.map((r) => (
              <li key={r}>{r}</li>
            ))}
          </ul>
        </details>
      ) : null}
    </div>
  );
}

function ProfileList({ title, items }: { title: string; items: string[] }) {
  return (
    <div className="mt-4">
      <h3 className="text-sm font-medium text-ink">{title}</h3>
      <ul className="mt-1.5 list-disc space-y-1 pl-5 text-sm text-ink-2">
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </div>
  );
}

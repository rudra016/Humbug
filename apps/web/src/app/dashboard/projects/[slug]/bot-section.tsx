"use client";

import { useState, useTransition } from "react";
import type { AgentCap, ProjectToken } from "@/lib/token-types";
import { AgentAccess } from "./agent-access";
import { updateBotContext } from "./actions";
import { NextStep, useShell } from "./project-shell";
import { TestConnection } from "./test-connection";

export type BotRow = { label: string; value: string; mono?: boolean };

/** Step 1: where Humbug sends each message, and a quick check that it answers. */
export function BotSection({
  slug,
  canWrite,
  canManageTokens,
  rows,
  botContext,
  tokens,
  agentCap,
  tokensError,
}: {
  slug: string;
  canWrite: boolean;
  /** Owners and admins manage API tokens and the agent cap. */
  canManageTokens: boolean;
  /** Formatted on the server, so dates match between server and browser. */
  rows: BotRow[];
  /** Optional system prompt stored as project.bot_context. */
  botContext: string | null;
  tokens: ProjectToken[];
  agentCap: AgentCap | null;
  tokensError?: string;
}) {
  const { progress, updateProgress } = useShell();
  const ready = progress.connected || progress.analysis === "done";

  return (
    <section>
      <h2 className="font-display text-xl font-semibold tracking-tight">Bot</h2>
      <p className="mt-2 text-sm text-ink-2">
        Where Humbug sends each message. Change it with Edit above.
      </p>
      <dl className="mt-5 max-w-2xl space-y-2.5 text-sm">
        {rows.map((r) => (
          <div key={r.label} className="grid grid-cols-[5.5rem_1fr] gap-2">
            <dt className="text-ink-3">{r.label}</dt>
            <dd
              className={`break-all ${
                r.mono ? "font-mono text-[13px] text-ink-2" : "tabular-nums text-ink-2"
              }`}
            >
              {r.value}
            </dd>
          </div>
        ))}
      </dl>
      <div className="mt-6 max-w-2xl">
        <TestConnection
          slug={slug}
          canWrite={canWrite}
          onResult={(ok) => {
            if (ok) updateProgress({ connected: true });
          }}
        />
      </div>

      <SystemPrompt slug={slug} canWrite={canWrite} initial={botContext} />

      <AgentAccess
        slug={slug}
        canManage={canManageTokens}
        initialTokens={tokens}
        initialCap={agentCap}
        loadError={tokensError}
      />

      {ready && progress.analysis !== "done" ? (
        <NextStep to="analysis">Next: analyze the bot</NextStep>
      ) : null}
    </section>
  );
}

function SystemPrompt({
  slug,
  canWrite,
  initial,
}: {
  slug: string;
  canWrite: boolean;
  initial: string | null;
}) {
  const [value, setValue] = useState(initial ?? "");
  const [saved, setSaved] = useState(initial ?? "");
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const dirty = value !== saved;

  // Viewers: show read-only when something is saved; hide when empty.
  if (!canWrite && !saved) return null;

  function save() {
    if (!canWrite || pending || !dirty) return;
    setError(null);
    startTransition(async () => {
      const res = await updateBotContext(slug, value);
      if (!res.ok) {
        setError(res.fields?.bot_context || res.error);
        return;
      }
      const next = res.bot_context ?? "";
      setValue(next);
      setSaved(next);
    });
  }

  return (
    <div className="mt-8 max-w-2xl">
      <p className="text-[15px] font-medium text-ink">System prompt</p>
      <p className="mt-1 text-sm text-ink-2">
        Helps Humbug say where a problem probably lives. Never sent to the bot or the caller.
      </p>

      {canWrite ? (
        <>
          <textarea
            id="bot-system-prompt"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            rows={8}
            disabled={pending}
            placeholder="Paste the bot’s system prompt (optional)"
            className="mt-3 w-full resize-y rounded-control border border-line bg-paper px-3 py-2 text-sm leading-relaxed text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
            aria-label="System prompt"
          />
          <div className="mt-2.5 flex items-center gap-3">
            <button
              type="button"
              onClick={save}
              disabled={pending || !dirty}
              className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              {pending ? "Saving…" : "Save"}
            </button>
            {dirty && !pending ? (
              <span className="text-sm text-ink-3">Unsaved changes</span>
            ) : null}
            {!dirty && saved ? (
              <span className="text-sm text-ink-3">Saved</span>
            ) : null}
          </div>
          {error ? (
            <p className="mt-2 text-sm text-fail" role="alert">
              {error}
            </p>
          ) : null}
        </>
      ) : (
        <p className="mt-3 whitespace-pre-wrap break-words rounded-control border border-line bg-paper px-3 py-2 text-sm leading-relaxed text-ink-2">
          {saved}
        </p>
      )}
    </div>
  );
}

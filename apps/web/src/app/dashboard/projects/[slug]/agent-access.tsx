"use client";

import { useState, useTransition } from "react";
import { Check, Copy, Trash2 } from "lucide-react";
import type { AgentCap, ProjectToken } from "@/lib/token-types";
import {
  createProjectToken,
  revokeProjectToken,
  setAgentCap,
} from "./actions";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
/** docs/api.md: POST /mcp (not under /v1). */
const MCP_URL = `${API_URL.replace(/\/$/, "")}/mcp`;

/** Project API tokens, daily agent spend cap, and MCP setup lines. */
export function AgentAccess({
  slug,
  canManage,
  initialTokens,
  initialCap,
  loadError,
  embedded = false,
}: {
  slug: string;
  /** Owners and admins only (matches the tokens API). */
  canManage: boolean;
  initialTokens: ProjectToken[];
  initialCap: AgentCap | null;
  loadError?: string;
  /** When true, skip the outer "Agent access" heading (parent section has one). */
  embedded?: boolean;
}) {
  if (!canManage) {
    return (
      <div className={`${embedded ? "mt-6" : "mt-10"} max-w-2xl`}>
        {!embedded ? (
          <p className="text-[15px] font-medium text-ink">Agent access</p>
        ) : null}
        <p className={`${embedded ? "" : "mt-1"} text-sm text-ink-2`}>
          API tokens let Claude Code or Cursor read this project and start
          rechecks. Ask an owner or admin to create one.
        </p>
      </div>
    );
  }

  return (
    <div className={`${embedded ? "mt-6" : "mt-10"} max-w-2xl space-y-10`}>
      {!embedded ? (
        <div>
          <p className="text-[15px] font-medium text-ink">Agent access</p>
          <p className="mt-1 text-sm text-ink-2">
            Tokens for coding agents. They can read rounds, issues and briefs, and
            start rechecks under the daily cap.
          </p>
          {loadError ? (
            <p className="mt-3 text-sm text-fail" role="alert">
              {loadError}
            </p>
          ) : null}
        </div>
      ) : loadError ? (
        <p className="text-sm text-fail" role="alert">
          {loadError}
        </p>
      ) : null}

      {!loadError && initialCap ? (
        <SpendingCap slug={slug} initial={initialCap} />
      ) : null}

      {!loadError ? (
        <TokensPanel slug={slug} initial={initialTokens} />
      ) : null}

      <McpSetup />
    </div>
  );
}

function SpendingCap({ slug, initial }: { slug: string; initial: AgentCap }) {
  const [cap, setCap] = useState(initial);
  const [draft, setDraft] = useState(String(initial.daily_usd));
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const dirty = Number(draft) !== cap.daily_usd;

  function save() {
    const n = Number(draft);
    if (pending || Number.isNaN(n)) return;
    setError(null);
    startTransition(async () => {
      const res = await setAgentCap(slug, n);
      if (!res.ok) {
        setError(res.fields?.daily_usd || res.error);
        return;
      }
      setCap(res.cap);
      setDraft(String(res.cap.daily_usd));
    });
  }

  return (
    <div>
      <p className="text-[15px] font-medium text-ink">Daily spending cap</p>
      <p className="mt-1 text-sm text-ink-2">
        Dollars per UTC day for rechecks started with a token. App-started rounds
        never count. $0 stops agent rechecks.
      </p>
      <p className="mt-3 text-sm tabular-nums text-ink-2">
        Spent today:{" "}
        <span className="font-medium text-ink">
          ${cap.spent_today_usd.toFixed(2)}
        </span>
        <span className="text-ink-3"> of </span>
        <span className="font-medium text-ink">${cap.daily_usd.toFixed(2)}</span>
      </p>
      <div className="mt-3 flex flex-wrap items-end gap-2">
        <div>
          <label htmlFor="agent-cap" className="block text-sm font-medium text-ink">
            Cap (USD / day)
          </label>
          <input
            id="agent-cap"
            type="number"
            min={0}
            max={1000}
            step={0.5}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            disabled={pending}
            className="mt-1.5 w-28 rounded-control border border-line bg-paper px-3 py-2 text-sm tabular-nums text-ink outline-none focus:border-line-strong disabled:opacity-60"
          />
        </div>
        <button
          type="button"
          onClick={save}
          disabled={pending || !dirty}
          className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          {pending ? "Saving…" : "Save cap"}
        </button>
      </div>
      {error ? (
        <p className="mt-2 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function TokensPanel({
  slug,
  initial,
}: {
  slug: string;
  initial: ProjectToken[];
}) {
  const [tokens, setTokens] = useState(initial);
  const [name, setName] = useState("");
  const [secret, setSecret] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function create() {
    if (pending || !name.trim()) return;
    setError(null);
    setSecret(null);
    startTransition(async () => {
      const res = await createProjectToken(slug, name.trim());
      if (!res.ok) {
        setError(res.fields?.name || res.error);
        return;
      }
      setTokens((list) => [res.token, ...list]);
      setSecret(res.secret);
      setName("");
    });
  }

  function revoke(id: string) {
    if (pending) return;
    setError(null);
    startTransition(async () => {
      const res = await revokeProjectToken(slug, id);
      if (!res.ok) {
        setError(res.error);
        return;
      }
      setTokens((list) => list.filter((t) => t.id !== id));
      setSecret(null);
    });
  }

  return (
    <div>
      <p className="text-[15px] font-medium text-ink">API tokens</p>
      <p className="mt-1 text-sm text-ink-2">
        The secret is shown once when you create it. Use it as{" "}
        <span className="font-mono text-[13px]">Bearer hb_…</span>.
      </p>

      <div className="mt-3 flex flex-wrap items-end gap-2">
        <div className="min-w-[12rem] flex-1">
          <label htmlFor="token-name" className="block text-sm font-medium text-ink">
            Name
          </label>
          <input
            id="token-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            maxLength={60}
            placeholder="Claude Code on my laptop"
            disabled={pending}
            className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
          />
        </div>
        <button
          type="button"
          onClick={create}
          disabled={pending || !name.trim()}
          className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          {pending ? "Creating…" : "Create token"}
        </button>
      </div>

      {secret ? <SecretOnce secret={secret} /> : null}

      {error ? (
        <p className="mt-2 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}

      {tokens.length === 0 ? (
        <p className="mt-4 text-sm text-ink-3">No tokens yet.</p>
      ) : (
        <ul className="mt-4 space-y-2" aria-label="API tokens">
          {tokens.map((t) => (
            <li
              key={t.id}
              className="flex flex-wrap items-center gap-3 rounded-card border border-line bg-card px-4 py-3 shadow-hairline"
            >
              <div className="min-w-0 flex-1">
                <p className="font-medium text-ink">{t.name}</p>
                <p className="mt-0.5 text-[13px] text-ink-3">
                  <span className="font-mono text-[12px]">{t.prefix}…</span>
                  <span> · </span>
                  Created {formatWhen(t.created_at)}
                  <span> · </span>
                  {t.last_used_at
                    ? `Last used ${formatWhen(t.last_used_at)}`
                    : "Never used"}
                </p>
              </div>
              <button
                type="button"
                onClick={() => revoke(t.id)}
                disabled={pending}
                className="inline-flex items-center gap-1.5 rounded-control border border-line px-2.5 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
              >
                <Trash2 className="size-3.5" aria-hidden />
                Revoke
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function SecretOnce({ secret }: { secret: string }) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(secret);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      /* ignore */
    }
  }

  return (
    <div className="mt-4 rounded-card border border-line bg-accent-wash/40 px-4 py-3">
      <p className="text-sm font-medium text-ink">Copy this secret now</p>
      <p className="mt-1 text-[13px] text-ink-2">
        Humbug won’t show it again. Store it with your agent.
      </p>
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <code className="min-w-0 flex-1 break-all rounded-control border border-line bg-paper px-3 py-2 font-mono text-[12px] text-ink">
          {secret}
        </code>
        <button
          type="button"
          onClick={copy}
          className="inline-flex shrink-0 items-center gap-1.5 rounded-control border border-line bg-card px-3 py-2 text-sm font-medium text-ink hover:bg-paper-sunk"
        >
          {copied ? (
            <Check className="size-3.5 text-pass" aria-hidden />
          ) : (
            <Copy className="size-3.5 text-ink-2" aria-hidden />
          )}
          {copied ? "Copied" : "Copy"}
        </button>
      </div>
    </div>
  );
}

function McpSetup() {
  const claudeLine = `claude mcp add --transport http humbug ${MCP_URL} \\\n  --header "Authorization: Bearer hb_..."`;
  const cursorJson = `{
  "mcpServers": {
    "humbug": {
      "url": "${MCP_URL}",
      "headers": { "Authorization": "Bearer \${env:HUMBUG_TOKEN}" }
    }
  }
}`;

  return (
    <div>
      <p className="text-[15px] font-medium text-ink">MCP setup</p>
      <p className="mt-1 text-sm text-ink-2">
        Create a token above, then add the server to the agent. Keep the token out of
        git. A bot on localhost needs the local runner; hosted workers can’t reach it.
      </p>

      <p className="mt-4 text-sm font-medium text-ink">Claude Code</p>
      <CopyableBlock text={claudeLine} />

      <p className="mt-4 text-sm font-medium text-ink">Cursor</p>
      <p className="mt-1 text-[13px] text-ink-3">
        Add to{" "}
        <span className="font-mono text-[12px]">.cursor/mcp.json</span>
        ; set{" "}
        <span className="font-mono text-[12px]">HUMBUG_TOKEN</span> in the
        environment.
      </p>
      <CopyableBlock text={cursorJson} />
    </div>
  );
}

function CopyableBlock({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      /* ignore */
    }
  }

  return (
    <div className="mt-1.5">
      <pre className="overflow-x-auto rounded-control border border-line bg-paper px-3 py-2 font-mono text-[12px] leading-relaxed text-ink-2 whitespace-pre-wrap break-all">
        {text}
      </pre>
      <button
        type="button"
        onClick={copy}
        className="mt-1.5 inline-flex items-center gap-1.5 text-[13px] text-ink-2 hover:text-ink"
      >
        {copied ? (
          <Check className="size-3.5 text-pass" aria-hidden />
        ) : (
          <Copy className="size-3.5" aria-hidden />
        )}
        {copied ? "Copied" : "Copy"}
      </button>
    </div>
  );
}

function formatWhen(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

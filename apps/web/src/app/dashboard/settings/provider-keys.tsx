"use client";

import { useState, useTransition } from "react";
import {
  PROVIDERS,
  type ProviderId,
  type ProviderKey,
} from "@/lib/api-types";
import { deleteProviderKey, putProviderKey } from "./actions";

export function ProviderKeysPanel({
  initial,
  canManage,
}: {
  initial: ProviderKey[];
  canManage: boolean;
}) {
  const [keys, setKeys] = useState(initial);
  const [error, setError] = useState<string | null>(null);

  function upsertLocal(next: ProviderKey) {
    setKeys((list) => {
      const rest = list.filter((k) => k.provider !== next.provider);
      return [...rest, next].sort((a, b) => a.provider.localeCompare(b.provider));
    });
  }

  function removeLocal(provider: string) {
    setKeys((list) => list.filter((k) => k.provider !== provider));
  }

  return (
    <div className="mt-8 max-w-xl space-y-4">
      {error ? (
        <p className="text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}

      <ul className="space-y-4" aria-label="Provider keys">
        {PROVIDERS.map(({ id, label }) => {
          const stored = keys.find((k) => k.provider === id);
          return (
            <li
              key={id}
              className="rounded-card border border-line bg-card p-5 shadow-hairline"
            >
              <ProviderRow
                provider={id}
                label={label}
                stored={stored}
                canManage={canManage}
                onError={setError}
                onSaved={(key) => {
                  setError(null);
                  upsertLocal(key);
                }}
                onRemoved={() => {
                  setError(null);
                  removeLocal(id);
                }}
              />
            </li>
          );
        })}
      </ul>
    </div>
  );
}

function ProviderRow({
  provider,
  label,
  stored,
  canManage,
  onSaved,
  onRemoved,
  onError,
}: {
  provider: ProviderId;
  label: string;
  stored?: ProviderKey;
  canManage: boolean;
  onSaved: (key: ProviderKey) => void;
  onRemoved: () => void;
  onError: (message: string | null) => void;
}) {
  const [draft, setDraft] = useState("");
  const [pending, startTransition] = useTransition();

  function save() {
    const key = draft.trim();
    if (!key || pending) return;
    startTransition(async () => {
      const res = await putProviderKey(provider, key);
      if (!res.ok) {
        onError(res.fields?.key ? `Key: ${res.fields.key}` : res.error);
        return;
      }
      if (!res.key) {
        onError("Save failed.");
        return;
      }
      setDraft("");
      onSaved(res.key);
    });
  }

  function remove() {
    if (pending) return;
    startTransition(async () => {
      const res = await deleteProviderKey(provider);
      if (!res.ok) {
        onError(res.error);
        return;
      }
      setDraft("");
      onRemoved();
    });
  }

  return (
    <div>
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h3 className="text-[15px] font-medium text-ink">{label}</h3>
        {stored ? (
          <p className="text-[13px] text-ink-2">
            <span className="font-mono text-ink">••••{stored.last4}</span>
            <span className="text-ink-3"> · </span>
            <span className="tabular-nums">{formatDate(stored.created_at)}</span>
          </p>
        ) : (
          <p className="text-[13px] text-ink-3">Not set</p>
        )}
      </div>

      {canManage ? (
        <div className="mt-3 space-y-2">
          <label className="block text-sm text-ink-2" htmlFor={`key-${provider}`}>
            {stored ? "Replace key" : "API key"}
          </label>
          <input
            id={`key-${provider}`}
            type="password"
            autoComplete="off"
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            disabled={pending}
            placeholder="Paste key"
            className="w-full rounded-control border border-line bg-paper px-3 py-2 font-mono text-sm text-ink outline-none placeholder:font-sans placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
          />
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={save}
              disabled={pending || !draft.trim()}
              className="rounded-control bg-accent px-3 py-1.5 text-[13px] font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              {pending ? "Saving…" : stored ? "Replace" : "Save"}
            </button>
            {stored ? (
              <button
                type="button"
                onClick={remove}
                disabled={pending}
                className="rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk disabled:opacity-60"
              >
                Remove
              </button>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

"use client";

import { useState, useTransition } from "react";
import { Save, Trash2, CircleCheck } from "lucide-react";
import { ProviderIcon } from "@/components/provider-icon";
import {
  PROVIDERS,
  type ProviderId,
  type ProviderKey,
} from "@/lib/api-types";
import { checkProviderKey, deleteProviderKey, putProviderKey } from "./actions";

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
    <div className="mt-4 space-y-3">
      {error ? (
        <p className="text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}

      <ul className="space-y-3" aria-label="Provider keys">
        {PROVIDERS.map(({ id, label }) => {
          const stored = keys.find((k) => k.provider === id);
          return (
            <li
              key={id}
              className="rounded-card border border-line bg-card px-4 py-4 shadow-hairline sm:px-5"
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
  const [checkNote, setCheckNote] = useState<string | null>(null);
  const [checkFail, setCheckFail] = useState(false);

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
      setCheckNote(null);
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
      setCheckNote(null);
      onRemoved();
    });
  }

  function check() {
    if (pending || !stored) return;
    startTransition(async () => {
      const res = await checkProviderKey(provider);
      if (!res.ok) {
        setCheckFail(true);
        setCheckNote(res.error);
        onError(null);
        return;
      }
      setCheckFail(false);
      const n = res.models.length;
      setCheckNote(
        n === 1 ? "Key works · 1 model available" : `Key works · ${n} models available`,
      );
      onError(null);
    });
  }

  return (
    <div>
      <div className="flex flex-wrap items-center gap-3">
        <ProviderIcon provider={provider} className="size-5 text-ink-2" />
        <div className="min-w-0 flex-1">
          <h3 className="text-[15px] font-medium text-ink">{label}</h3>
          {stored ? (
            <p className="mt-0.5 text-[13px] text-ink-2">
              <span className="font-mono text-ink">••••{stored.last4}</span>
              <span className="text-ink-3"> · added </span>
              <span className="tabular-nums">{formatDate(stored.created_at)}</span>
            </p>
          ) : (
            <p className="mt-0.5 text-[13px] text-ink-3">Not set</p>
          )}
          {checkNote ? (
            <p
              className={`mt-1 text-[13px] ${checkFail ? "text-fail" : "text-pass"}`}
              role={checkFail ? "alert" : "status"}
            >
              {checkNote}
            </p>
          ) : null}
        </div>
      </div>

      {canManage ? (
        <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-end">
          <div className="min-w-0 flex-1">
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
              className="mt-1 w-full rounded-control border border-line bg-paper px-3 py-2 font-mono text-sm text-ink outline-none placeholder:font-sans placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60"
            />
          </div>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={save}
              disabled={pending || !draft.trim()}
              className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3 py-2 text-[13px] font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              <Save className="size-3.5" aria-hidden />
              {pending ? "Saving…" : stored ? "Replace" : "Save"}
            </button>
            {stored ? (
              <>
                <button
                  type="button"
                  onClick={check}
                  disabled={pending}
                  className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-2 text-[13px] text-ink-2 hover:bg-paper-sunk disabled:opacity-60"
                >
                  <CircleCheck className="size-3.5" aria-hidden />
                  Check key
                </button>
                <button
                  type="button"
                  onClick={remove}
                  disabled={pending}
                  className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-2 text-[13px] text-ink-2 hover:bg-paper-sunk disabled:opacity-60"
                >
                  <Trash2 className="size-3.5" aria-hidden />
                  Remove
                </button>
              </>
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

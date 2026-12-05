"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useActionState, useEffect, type ComponentProps } from "react";
import { StatusPill } from "@/components/status-pill";
import type { ProviderId } from "@/lib/api-types";
import type { Round } from "@/lib/round-types";
import { createRound, type CreateRoundState } from "./actions";

const PROVIDER_LABEL: Record<string, string> = {
  anthropic: "Anthropic",
  openai: "OpenAI",
  gemini: "Gemini",
};

export function RoundsSection({
  slug,
  initial,
  canWrite,
  families,
  loadError,
}: {
  slug: string;
  initial: Round[];
  canWrite: boolean;
  /** Provider families that have a key in this workspace. */
  families: ProviderId[];
  loadError?: string;
}) {
  return (
    <section className="mt-12">
      <h2 className="font-display text-xl font-semibold tracking-tight">Rounds</h2>
      <p className="mt-2 max-w-xl text-sm text-ink-2">
        Run every enabled persona against the bot. Refresh the round page for progress
        until live updates land.
      </p>

      {loadError ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {loadError}
        </p>
      ) : null}

      {canWrite ? (
        <NewRoundForm slug={slug} families={families} />
      ) : (
        <p className="mt-4 text-sm text-ink-3">Ask a workspace member to start a round.</p>
      )}

      {!loadError && initial.length === 0 ? (
        <p className="mt-6 text-sm text-ink-3">No rounds yet.</p>
      ) : null}

      {initial.length > 0 ? (
        <ul className="mt-6 max-w-xl space-y-3" aria-label="Rounds">
          {initial.map((round) => (
            <li key={round.id}>
              <Link
                href={`/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(round.id)}`}
                className="block rounded-card border border-line bg-card px-4 py-3 shadow-hairline hover:border-line-strong"
              >
                <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
                  <span className="font-medium text-ink">{round.label || "Round"}</span>
                  <StatusPill status={round.status} />
                  <span className="text-[13px] tabular-nums text-ink-3">
                    {round.counts.done}/{round.total}
                  </span>
                  <span className="ml-auto text-[12px] tabular-nums text-ink-3">
                    {formatDate(round.created_at)}
                  </span>
                </div>
                <p className="mt-1 text-[12px] text-ink-3">
                  {PROVIDER_LABEL[round.caller.family] ?? round.caller.family}
                  {round.caller.model ? (
                    <>
                      <span> · </span>
                      <span className="font-mono">{round.caller.model}</span>
                    </>
                  ) : null}
                </p>
              </Link>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}

function NewRoundForm({ slug, families }: { slug: string; families: ProviderId[] }) {
  const router = useRouter();
  const [state, action, pending] = useActionState(createRound, {} as CreateRoundState);
  const defaultFamily = families[0] ?? "openai";

  useEffect(() => {
    if (state.roundId) {
      router.push(
        `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(state.roundId)}`,
      );
      router.refresh();
    }
  }, [state.roundId, slug, router]);

  return (
    <form
      action={action}
      className="mt-5 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline"
    >
      <h3 className="text-[15px] font-medium text-ink">New round</h3>
      <input type="hidden" name="slug" value={slug} />

      <div className="mt-4 space-y-3">
        <Field
          label="Label"
          name="label"
          placeholder="Optional"
          defaultValue={state.values?.label}
          error={state.fields?.label}
        />
        <Field
          label="Repeats"
          name="repeats"
          type="number"
          min={1}
          max={10}
          defaultValue={state.values?.repeats ?? "3"}
          error={state.fields?.repeats}
        />
        <div>
          <label htmlFor="round-family" className="block text-sm font-medium text-ink">
            Caller
          </label>
          {families.length === 0 ? (
            <p className="mt-1.5 text-sm text-ink-2">
              Add a provider key in{" "}
              <Link href="/dashboard/settings" className="underline-offset-2 hover:underline">
                Settings
              </Link>{" "}
              before starting a round.
            </p>
          ) : (
            <select
              id="round-family"
              name="family"
              defaultValue={state.values?.family ?? defaultFamily}
              className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none focus:border-line-strong"
            >
              {families.map((id) => (
                <option key={id} value={id}>
                  {PROVIDER_LABEL[id] ?? id}
                </option>
              ))}
            </select>
          )}
          {state.fields?.caller ? (
            <p className="mt-1.5 text-sm text-fail" role="alert">
              {state.fields.caller}
            </p>
          ) : null}
        </div>
        <Field
          label="Model"
          name="model"
          placeholder="Optional (required for Gemini)"
          defaultValue={state.values?.model}
          error={state.fields?.model}
          className="font-mono"
        />
        {state.fields?.personas ? (
          <p className="text-sm text-fail" role="alert">
            {state.fields.personas}
          </p>
        ) : null}
        {state.fields?.max_turns ? (
          <p className="text-sm text-fail" role="alert">
            {state.fields.max_turns}
          </p>
        ) : null}
      </div>

      {state.error ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {state.error}
        </p>
      ) : null}

      <button
        type="submit"
        disabled={pending || families.length === 0}
        className="mt-4 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
      >
        {pending ? "Starting…" : "Start round"}
      </button>
    </form>
  );
}

function Field({
  label,
  name,
  error,
  className,
  ...input
}: {
  label: string;
  name: string;
  error?: string;
  className?: string;
} & ComponentProps<"input">) {
  const id = `round-${name}`;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
      </label>
      <input
        id={id}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        className={`mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong ${className ?? ""}`}
        {...input}
      />
      {error ? (
        <p id={`${id}-error`} className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

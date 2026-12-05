"use client";

import Link from "next/link";
import { useActionState, useState, type ComponentProps } from "react";
import { StatusPill } from "@/components/status-pill";
import type { ProviderId } from "@/lib/api-types";
import type { Round } from "@/lib/round-types";
import { createRound, type CreateRoundState } from "./actions";

const PROVIDER_ORDER: ProviderId[] = ["anthropic", "openai", "gemini", "groq"];

const PROVIDER_LABEL: Record<string, string> = {
  anthropic: "Anthropic",
  openai: "OpenAI",
  gemini: "Gemini",
  groq: "Groq",
};

function orderedFamilies(families: ProviderId[]): ProviderId[] {
  return PROVIDER_ORDER.filter((id) => families.includes(id));
}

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
    <section className="mt-10">
      <h2 className="font-display text-xl font-semibold tracking-tight">Rounds</h2>
      <p className="mt-2 text-sm text-ink-2">
        Run every enabled persona against the bot. Open a round to watch progress live.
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
        <ul className="mt-6 space-y-3" aria-label="Rounds">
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
                  Caller {PROVIDER_LABEL[round.caller.family] ?? round.caller.family}
                  {round.caller.model ? (
                    <>
                      <span> · </span>
                      <span className="font-mono">{round.caller.model}</span>
                    </>
                  ) : null}
                  {round.validator ? (
                    <>
                      <span> · </span>
                      Validator {PROVIDER_LABEL[round.validator.family] ?? round.validator.family}
                      {round.validator.model ? (
                        <>
                          <span> · </span>
                          <span className="font-mono">{round.validator.model}</span>
                        </>
                      ) : null}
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
  const [state, action, pending] = useActionState(createRound, {} as CreateRoundState);
  const available = orderedFamilies(families);
  const defaultCaller = available[0] ?? "openai";
  const [callerFamily, setCallerFamily] = useState<string>(
    state.values?.family ?? defaultCaller,
  );

  // Same family is allowed only for groq (different model makers on one key).
  const validatorChoices = available.filter(
    (id) => id !== callerFamily || (callerFamily === "groq" && id === "groq"),
  );
  const defaultValidator = validatorChoices.find((id) => id !== callerFamily) ?? validatorChoices[0] ?? "";
  const onlyOneKey = available.length === 1 && available[0] !== "groq";

  return (
    <form
      action={action}
      className="mt-5 w-full rounded-card border border-line bg-card p-5 shadow-hairline"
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

        <div className="grid gap-3 sm:grid-cols-2">
          <div>
            <label htmlFor="round-family" className="block text-sm font-medium text-ink">
              Caller
            </label>
            {available.length === 0 ? (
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
                value={callerFamily}
                onChange={(e) => setCallerFamily(e.target.value)}
                className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none focus:border-line-strong"
              >
                {available.map((id) => (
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

          <div>
            <label htmlFor="round-validator" className="block text-sm font-medium text-ink">
              Validator
            </label>
            {onlyOneKey ? (
              <p className="mt-1.5 text-sm text-ink-2">
                Scoring needs a key for a second provider. Add one in{" "}
                <Link href="/dashboard/settings" className="underline-offset-2 hover:underline">
                  Settings
                </Link>
                .
              </p>
            ) : validatorChoices.length > 0 ? (
              <select
                id="round-validator"
                name="validator_family"
                defaultValue={state.values?.validator_family ?? defaultValidator}
                key={`validator-${callerFamily}`}
                className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none focus:border-line-strong"
              >
                {validatorChoices.map((id) => (
                  <option key={id} value={id}>
                    {PROVIDER_LABEL[id] ?? id}
                  </option>
                ))}
              </select>
            ) : (
              <p className="mt-1.5 text-sm text-ink-3">Pick a caller first.</p>
            )}
            {state.fields?.validator ? (
              <p className="mt-1.5 text-sm text-fail" role="alert">
                {state.fields.validator}
              </p>
            ) : null}
          </div>
        </div>

        <div className="grid gap-3 sm:grid-cols-2">
          <Field
            label="Caller model"
            name="model"
            placeholder={
              callerFamily === "groq"
                ? "openai/gpt-oss-20b"
                : "Optional (required for Gemini)"
            }
            defaultValue={state.values?.model}
            error={state.fields?.model}
            className="font-mono"
          />
          <Field
            label="Validator model"
            name="validator_model"
            placeholder={
              callerFamily === "groq" || defaultValidator === "groq"
                ? "qwen/qwen3.8-27b"
                : "Optional (required for Gemini)"
            }
            defaultValue={state.values?.validator_model}
            disabled={onlyOneKey}
            className="font-mono"
          />
        </div>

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
        disabled={pending || available.length === 0}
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
        className={`mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong disabled:opacity-60 ${className ?? ""}`}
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
  // UTC so SSR and the client agree (avoids hydration mismatch).
  return d.toLocaleString("en-GB", {
    timeZone: "UTC",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
}

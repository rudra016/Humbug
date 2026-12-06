"use client";

import Link from "next/link";
import {
  useActionState,
  useCallback,
  useEffect,
  useRef,
  useState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { Plus } from "lucide-react";
import { AuthProblemHint } from "@/components/auth-problem-hint";
import { ProviderIcon } from "@/components/provider-icon";
import { isAuthSetupProblem } from "@/lib/edit-bot-auth";
import { StatusPill } from "@/components/status-pill";
import {
  modelChoiceLabel,
  modelChoiceValue,
  type ModelsResponse,
  type OfferedModel,
} from "@/lib/api-types";
import type { Round } from "@/lib/round-types";
import { createRound, type CreateRoundState } from "./actions";
import { useShell } from "./project-shell";

const PROVIDER_LABEL: Record<string, string> = {
  anthropic: "Anthropic",
  openai: "OpenAI",
  gemini: "Gemini",
  groq: "Groq",
};

export function RoundsSection({
  slug,
  initial,
  canWrite,
  models,
  modelsError,
  loadError,
}: {
  slug: string;
  initial: Round[];
  canWrite: boolean;
  models: ModelsResponse | null;
  modelsError?: string;
  loadError?: string;
}) {
  const { progress } = useShell();
  // A round needs someone to talk to the bot.
  const ready = progress.personas > 0;

  return (
    <section>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="font-display text-xl font-semibold tracking-tight">Rounds</h2>
          <p className="mt-2 text-sm text-ink-2">
            Run every enabled persona against the bot. Open a round to watch progress live.
          </p>
        </div>
        {canWrite && ready ? (
          <NewRoundButton slug={slug} models={models} modelsError={modelsError} />
        ) : null}
      </div>

      {loadError ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {loadError}
        </p>
      ) : null}

      {!ready ? <NeedsSetup /> : null}

      {ready && !canWrite ? (
        <p className="mt-4 text-sm text-ink-3">Ask a workspace member to start a round.</p>
      ) : null}

      {ready && !loadError && initial.length === 0 ? (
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
                <dl className="mt-2 flex flex-wrap items-center gap-x-6 gap-y-1 text-[13px]">
                  <ModelPair label="Caller" model={round.caller} />
                  {round.validator ? (
                    <ModelPair label="Validator" model={round.validator} />
                  ) : null}
                </dl>
              </Link>
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}

/** One role and its model: the label stays quiet, the model reads first. */
function ModelPair({
  label,
  model,
}: {
  label: string;
  model: { family: string; model?: string };
}) {
  return (
    <div className="flex items-center gap-2">
      <dt className="text-ink-3">{label}</dt>
      <dd className="inline-flex items-center gap-1.5 text-ink">
        <ProviderIcon provider={model.family} className="size-3.5 shrink-0 text-ink-2" />
        <span>{PROVIDER_LABEL[model.family] ?? model.family}</span>
        {model.model ? (
          <span className="font-mono text-[12px] text-ink-2">{model.model}</span>
        ) : null}
      </dd>
    </div>
  );
}

/** Rounds before personas exist: say why, and point at the step that makes them. */
function NeedsSetup() {
  const { progress, select } = useShell();
  const analyzed = progress.analysis === "done";
  const [text, to, label] = progress.generating
    ? ([
        "Personas are being written from the bot analysis. Rounds can start once they’re ready.",
        "analysis",
        "Go to Bot analysis",
      ] as const)
    : analyzed
      ? (["Rounds need at least one persona to talk to the bot.", "personas", "Go to Personas"] as const)
      : ([
          "Rounds need personas, and personas come from the bot analysis.",
          "analysis",
          "Go to Bot analysis",
        ] as const);

  return (
    <div className="mt-5 rounded-card border border-dashed border-line px-5 py-6">
      <p className="text-sm text-ink-2">{text}</p>
      <button
        type="button"
        onClick={() => select(to)}
        className="mt-4 rounded-control border border-line bg-card px-3.5 py-2 text-sm font-medium text-ink shadow-hairline hover:bg-paper-sunk"
      >
        {label}
      </button>
    </div>
  );
}

function NewRoundButton({
  slug,
  models,
  modelsError,
}: {
  slug: string;
  models: ModelsResponse | null;
  modelsError?: string;
}) {
  const [opened, setOpened] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const { intent, clearIntent } = useShell();
  // Arriving from "Next: start a round" opens the form straight away.
  const open = opened || intent === "new-round";

  const close = useCallback(() => {
    setOpened(false);
    clearIntent();
  }, [clearIntent]);

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    if (open && !el.open) el.showModal();
    if (!open && el.open) el.close();
  }, [open]);

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    el.addEventListener("close", close);
    return () => el.removeEventListener("close", close);
  }, [close]);

  return (
    <>
      <button
        type="button"
        onClick={() => setOpened(true)}
        className="inline-flex shrink-0 items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover"
      >
        <Plus className="size-4" aria-hidden />
        New round
      </button>
      <dialog
        ref={dialogRef}
        aria-labelledby="new-round-title"
        className="fixed left-1/2 top-1/2 m-0 max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) close();
        }}
      >
        {/* Mounted only while open, so each opening starts from a clean form. */}
        {open ? (
          <NewRoundForm
            slug={slug}
            models={models}
            modelsError={modelsError}
            onCancel={close}
          />
        ) : null}
      </dialog>
    </>
  );
}

function NewRoundForm({
  slug,
  models,
  modelsError,
  onCancel,
}: {
  slug: string;
  models: ModelsResponse | null;
  modelsError?: string;
  onCancel: () => void;
}) {
  const [state, action, pending] = useActionState(createRound, {} as CreateRoundState);

  const callers = models?.caller ?? [];
  const validators = models?.validator ?? [];
  const defaultCaller = pickDefault(callers, state.values?.caller);
  const defaultValidator = pickDefault(validators, state.values?.validator);
  const canStart = Boolean(defaultCaller && callers.some((m) => m.key));

  return (
    <form action={action} className="p-5">
      <h2 id="new-round-title" className="font-display text-xl font-semibold tracking-tight">
        New round
      </h2>
      <p className="mt-2 text-sm text-ink-2">
        Every enabled persona talks to the bot as many times as you set in Repeats.
      </p>
      <input type="hidden" name="slug" value={slug} />

      <div className="mt-5 space-y-4">
        <Field
          label="Label"
          autoFocus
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

        {modelsError ? (
          <p className="text-sm text-fail" role="alert">
            {modelsError}
          </p>
        ) : null}

        <div className="grid gap-3 sm:grid-cols-2">
          <ModelSelect
            id="round-caller"
            label="Caller"
            name="caller"
            options={callers}
            defaultValue={defaultCaller}
            error={state.fields?.caller}
            empty={
              <>
                No caller models for this plan. Add a provider key in{" "}
                <Link href="/dashboard/settings" className="underline-offset-2 hover:underline">
                  Settings
                </Link>
                .
              </>
            }
          />
          <ModelSelect
            id="round-validator"
            label="Validator"
            name="validator"
            options={validators}
            defaultValue={defaultValidator}
            error={state.fields?.validator}
            empty={
              <>
                No validator models for this plan. Add a provider key in{" "}
                <Link href="/dashboard/settings" className="underline-offset-2 hover:underline">
                  Settings
                </Link>
                .
              </>
            }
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
        {state.fields?.bot_config ? (
          <div role="alert">
            <p className="text-sm text-fail">{state.fields.bot_config}</p>
            <AuthProblemHint message={state.fields.bot_config} />
          </div>
        ) : null}
      </div>

      {state.error && !state.fields?.bot_config ? (
        <div className="mt-3" role="alert">
          <p className="text-sm text-fail">{state.error}</p>
          {isAuthSetupProblem(state.error) ? (
            <AuthProblemHint message={state.error} />
          ) : null}
        </div>
      ) : null}

      <div className="mt-5 flex items-center justify-end gap-2">
        <button
          type="button"
          onClick={onCancel}
          className="rounded-control px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={pending || !canStart}
          className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          {pending ? "Starting…" : "Start round"}
        </button>
      </div>
    </form>
  );
}

function ModelSelect({
  id,
  label,
  name,
  options,
  defaultValue,
  error,
  empty,
}: {
  id: string;
  label: string;
  name: string;
  options: OfferedModel[];
  defaultValue?: string;
  error?: string;
  empty: ReactNode;
}) {
  if (options.length === 0) {
    return (
      <div>
        <p className="block text-sm font-medium text-ink">{label}</p>
        <p className="mt-1.5 text-sm text-ink-2">{empty}</p>
        {error ? (
          <p className="mt-1.5 text-sm text-fail" role="alert">
            {error}
          </p>
        ) : null}
      </div>
    );
  }

  const usableDefault =
    defaultValue && options.some((m) => modelChoiceValue(m) === defaultValue && m.key)
      ? defaultValue
      : modelChoiceValue(options.find((m) => m.default && m.key) ?? options.find((m) => m.key) ?? options[0]);

  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
      </label>
      <select
        id={id}
        name={name}
        defaultValue={usableDefault}
        className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 font-mono text-sm text-ink outline-none focus:border-line-strong"
      >
        {options.map((m) => {
          const value = modelChoiceValue(m);
          return (
            <option key={value} value={value} disabled={!m.key}>
              {modelChoiceLabel(m)}
            </option>
          );
        })}
      </select>
      {error ? (
        <p className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

function pickDefault(options: OfferedModel[], preferred?: string): string | undefined {
  if (preferred && options.some((m) => modelChoiceValue(m) === preferred)) {
    return preferred;
  }
  const def = options.find((m) => m.default && m.key) ?? options.find((m) => m.key);
  return def ? modelChoiceValue(def) : undefined;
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

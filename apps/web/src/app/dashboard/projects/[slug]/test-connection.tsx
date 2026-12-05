"use client";

import { useActionState, useState } from "react";
import { checkConnection, type CheckConnectionState } from "./actions";
import type { CheckStep } from "@/lib/api-types";

const initial: CheckConnectionState = {};

export function TestConnection({ slug, canWrite }: { slug: string; canWrite: boolean }) {
  const [state, action, pending] = useActionState(checkConnection, initial);

  if (!canWrite) return null;

  return (
    <section className="mt-8 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline">
      <h2 className="text-[15px] font-medium text-ink">Test connection</h2>
      <p className="mt-1 text-sm text-ink-2">
        Sends a short probe to the bot (start if configured, one say, end) and
        shows what came back.
      </p>

      <form action={action} className="mt-4 space-y-3">
        <input type="hidden" name="slug" value={slug} />
        <div>
          <label htmlFor="check-message" className="block text-sm font-medium text-ink">
            Message
          </label>
          <input
            id="check-message"
            name="message"
            defaultValue={state.message ?? ""}
            placeholder="Hi, what can you help me with?"
            maxLength={2000}
            className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong"
          />
        </div>
        <button
          type="submit"
          disabled={pending}
          className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          {pending ? "Testing…" : "Test connection"}
        </button>
      </form>

      {pending ? (
        <p className="mt-4 text-sm text-ink-2">Talking to the bot… this can take a while.</p>
      ) : null}

      {!pending && state.error ? (
        <p className="mt-4 text-sm text-fail" role="alert">
          {state.error}
        </p>
      ) : null}

      {!pending && state.result ? <CheckResultView result={state.result} /> : null}
    </section>
  );
}

function CheckResultView({ result }: { result: NonNullable<CheckConnectionState["result"]> }) {
  return (
    <div className="mt-5 space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <span
          className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${
            result.ok ? "text-pass" : "text-fail"
          }`}
        >
          {result.ok ? "Ok" : "Problem"}
        </span>
        {result.problem ? <p className="text-sm text-ink-2">{result.problem}</p> : null}
        {result.ok && !result.problem ? (
          <p className="text-sm text-ink-2">The bot answered and a reply was found.</p>
        ) : null}
      </div>

      {result.steps.length > 0 ? (
        <ul className="space-y-3">
          {result.steps.map((step, i) => (
            <StepRow key={`${step.event}-${i}`} step={step} />
          ))}
        </ul>
      ) : null}
    </div>
  );
}

function StepRow({ step }: { step: CheckStep }) {
  const [open, setOpen] = useState(false);
  const label = step.event.charAt(0).toUpperCase() + step.event.slice(1);

  return (
    <li className="rounded-control bg-paper px-3 py-2.5">
      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
        <span className="text-[13px] font-medium text-ink">{label}</span>
        <span className="text-[12px] tabular-nums text-ink-3">
          {step.status > 0 ? `HTTP ${step.status}` : "no response"}
          {step.latency_ms > 0 ? ` · ${step.latency_ms}ms` : ""}
        </span>
        {step.error ? (
          <span className="text-[12px] text-fail">{step.error}</span>
        ) : null}
        {step.ended ? (
          <span className="rounded-control bg-paper-sunk px-1.5 py-0.5 text-[11px] font-medium text-ink-2">
            Ended · {step.ended}
          </span>
        ) : null}
      </div>

      {step.reply ? (
        <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{step.reply}</p>
      ) : (
        <p className="mt-1.5 text-sm text-ink-3">No reply text.</p>
      )}

      {step.notes && step.notes.length > 0 ? (
        <p className="mt-1 text-[12px] text-ink-3">{step.notes.join(" · ")}</p>
      ) : null}

      {step.raw ? (
        <div className="mt-2">
          <button
            type="button"
            onClick={() => setOpen((v) => !v)}
            className="text-[12px] text-ink-3 underline-offset-2 hover:underline"
          >
            {open ? "Hide raw response" : "Raw response"}
          </button>
          {open ? (
            <pre className="mt-1.5 max-h-48 overflow-auto rounded-control border border-line bg-card p-2 font-mono text-[11px] leading-snug text-ink-2 whitespace-pre-wrap break-all">
              {step.raw}
            </pre>
          ) : null}
        </div>
      ) : null}
    </li>
  );
}

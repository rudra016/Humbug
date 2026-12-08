"use client";

import { useActionState, useEffect, useRef, useState, useTransition } from "react";
import { PlugZap } from "lucide-react";
import { AuthProblemHint } from "@/components/auth-problem-hint";
import { formatReplyLatency } from "@/lib/latency";
import { checkConnection, setReplyPath, type CheckConnectionState } from "./actions";
import type { CheckStep } from "@/lib/api-types";

const initial: CheckConnectionState = {};

export function TestConnection({
  slug,
  canWrite,
  compact = false,
  onResult,
}: {
  slug: string;
  canWrite: boolean;
  compact?: boolean;
  /** Called once per finished test with whether the bot answered properly. */
  onResult?: (ok: boolean) => void;
}) {
  const [state, action, pending] = useActionState(checkConnection, initial);
  const onResultRef = useRef(onResult);
  useEffect(() => {
    onResultRef.current = onResult;
  });
  useEffect(() => {
    if (state.result) onResultRef.current?.(state.result.ok);
  }, [state.result]);

  if (!canWrite) return null;

  const form = (
    <>
      {!compact ? (
        <>
          <h2 className="inline-flex items-center gap-2 text-[15px] font-medium text-ink">
            <PlugZap className="size-4 text-ink-2" aria-hidden />
            Test connection
          </h2>
          <p className="mt-1 text-sm text-ink-2">
            Sends a short probe (login when the bot needs it, then start if configured, one say,
            end) and shows what came back.
          </p>
        </>
      ) : (
        <p className="text-[13px] font-medium text-ink">Test connection</p>
      )}

      <form action={action} className={compact ? "mt-2 space-y-2" : "mt-4 space-y-3"}>
        <input type="hidden" name="slug" value={slug} />
        <div>
          {!compact ? (
            <label htmlFor="check-message" className="block text-sm font-medium text-ink">
              Message
            </label>
          ) : null}
          <input
            id="check-message"
            name="message"
            defaultValue={state.message ?? ""}
            placeholder="Hi, what can you help me with?"
            maxLength={2000}
            className={`${compact ? "" : "mt-1.5 "}w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong`}
          />
        </div>
        <button
          type="submit"
          disabled={pending}
          className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
        >
          <PlugZap className="size-3.5" aria-hidden />
          {pending ? "Testing…" : "Test connection"}
        </button>
      </form>

      {pending ? (
        <p className="mt-3 text-sm text-ink-2">Talking to the bot… this can take a while.</p>
      ) : null}

      {!pending && state.error ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {state.error}
        </p>
      ) : null}

      {!pending && state.result ? (
        <CheckResultView slug={slug} result={state.result} />
      ) : null}
    </>
  );

  if (compact) return <div>{form}</div>;

  return (
    <section className="mt-8 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline">
      {form}
    </section>
  );
}

function CheckResultView({
  slug,
  result,
}: {
  slug: string;
  result: NonNullable<CheckConnectionState["result"]>;
}) {
  return (
    <div className="mt-4 space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <span
          className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${
            result.ok ? "text-pass" : "text-fail"
          }`}
        >
          {result.ok ? "Ok" : "Problem"}
        </span>
        {result.problem ? (
          <div className="min-w-0 flex-1">
            <p className="text-sm text-ink-2">{result.problem}</p>
            <AuthProblemHint message={result.problem} />
          </div>
        ) : null}
        {result.ok && !result.problem ? (
          <p className="text-sm text-ink-2">The bot answered and a reply was found.</p>
        ) : null}
      </div>

      {result.steps.length > 0 ? (
        <ul className="space-y-2" aria-label="Check steps">
          {result.steps.map((step, i) => (
            <StepRow key={`${step.event}-${i}`} slug={slug} step={step} />
          ))}
        </ul>
      ) : null}
    </div>
  );
}

function StepRow({ slug, step }: { slug: string; step: CheckStep }) {
  const [open, setOpen] = useState(false);
  const [saved, setSaved] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const label =
    step.event === "login"
      ? "Login"
      : step.event.charAt(0).toUpperCase() + step.event.slice(1);

  const replyPath = step.reply_path?.trim() || "";

  function useReplyPath() {
    if (!replyPath || pending) return;
    setSaveError(null);
    startTransition(async () => {
      const res = await setReplyPath(slug, replyPath);
      if (!res.ok) {
        setSaveError(res.error);
        return;
      }
      setSaved(true);
    });
  }

  const streamed = (step.events ?? 0) > 0;
  const timing = formatReplyLatency(step.latency_ms, step.first_word_ms);

  return (
    <li className="rounded-control bg-paper px-3 py-2.5">
      <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
        <span className="text-[13px] font-medium text-ink">{label}</span>
        <span className="text-[12px] tabular-nums text-ink-3">
          {step.status > 0 ? `HTTP ${step.status}` : "no response"}
          {timing ? ` · ${timing}` : ""}
        </span>
        {streamed ? (
          <span className="text-[12px] text-ink-3">
            Streamed in {step.events} event{step.events === 1 ? "" : "s"}
          </span>
        ) : null}
        {step.error ? <span className="text-[12px] text-fail">{step.error}</span> : null}
      </div>

      {step.reply ? (
        <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{step.reply}</p>
      ) : (
        <p className="mt-1.5 text-sm text-ink-3">No reply text.</p>
      )}

      {replyPath ? (
        <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1">
          <p className="text-[13px] text-ink-2">
            Found the reply at{" "}
            <span className="font-mono text-[12px] text-ink">{replyPath}</span>
          </p>
          {saved ? (
            <span className="text-[12px] font-medium text-pass">Saved as reply path</span>
          ) : (
            <button
              type="button"
              onClick={useReplyPath}
              disabled={pending}
              className="text-[12px] font-medium text-ink underline-offset-2 hover:underline disabled:opacity-60"
            >
              {pending ? "Saving…" : "Use this"}
            </button>
          )}
          {saveError ? (
            <p className="w-full text-[12px] text-fail" role="alert">
              {saveError}
            </p>
          ) : null}
        </div>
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

"use client";

import { NextStep, useShell } from "./project-shell";
import { TestConnection } from "./test-connection";

export type BotRow = { label: string; value: string; mono?: boolean };

/** Step 1: where Humbug sends each message, and a quick check that it answers. */
export function BotSection({
  slug,
  canWrite,
  rows,
}: {
  slug: string;
  canWrite: boolean;
  /** Formatted on the server, so dates match between server and browser. */
  rows: BotRow[];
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

      {ready && progress.analysis !== "done" ? (
        <NextStep to="analysis">Next: analyze the bot</NextStep>
      ) : null}
    </section>
  );
}

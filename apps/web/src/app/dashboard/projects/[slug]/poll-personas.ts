"use client";

import type { Persona } from "@/lib/persona-types";
import { listProjectPersonas, type StarterPersonasResult } from "./actions";

/**
 * Poll GET personas on the client until `ready` (or timeout / abort).
 * Must stay on the client: a server action cannot take a callback or AbortSignal.
 */
export async function pollProjectPersonas(
  slug: string,
  ready: (personas: Persona[]) => boolean,
  opts?: { timeoutMs?: number; intervalMs?: number; signal?: AbortSignal },
): Promise<StarterPersonasResult> {
  const timeoutMs = opts?.timeoutMs ?? 45_000;
  const intervalMs = opts?.intervalMs ?? 1_500;
  const signal = opts?.signal;
  const start = Date.now();
  let last: StarterPersonasResult | null = null;

  while (Date.now() - start < timeoutMs) {
    if (signal?.aborted) {
      return { ok: false, error: "Cancelled." };
    }
    last = await listProjectPersonas(slug);
    if (last.ok && ready(last.personas)) return last;
    await sleep(intervalMs, signal);
    if (signal?.aborted) {
      return { ok: false, error: "Cancelled." };
    }
  }

  if (signal?.aborted) {
    return { ok: false, error: "Cancelled." };
  }
  last = await listProjectPersonas(slug);
  if (last.ok) return last;
  return last ?? { ok: false, error: "Couldn’t refresh personas." };
}

function sleep(ms: number, signal?: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    if (signal?.aborted) {
      resolve();
      return;
    }
    const t = setTimeout(() => {
      signal?.removeEventListener("abort", onAbort);
      resolve();
    }, ms);
    function onAbort() {
      clearTimeout(t);
      resolve();
    }
    signal?.addEventListener("abort", onAbort, { once: true });
  });
}

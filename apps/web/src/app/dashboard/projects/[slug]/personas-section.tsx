"use client";

import { useState, useTransition } from "react";
import { PersonaReviewGrid } from "@/components/persona-review";
import type { Persona } from "@/lib/persona-types";
import { addStarterPersonas, patchPersona } from "./actions";

export function PersonasSection({
  slug,
  initial,
  canWrite,
  loadError,
  generating,
  onPersonasChange,
}: {
  slug: string;
  initial: Persona[];
  canWrite: boolean;
  loadError?: string;
  /** First analysis is still writing personas. */
  generating?: boolean;
  onPersonasChange?: (personas: Persona[]) => void;
}) {
  const [personas, setPersonas] = useState(initial);
  const [error, setError] = useState<string | null>(loadError ?? null);
  const [pending, startTransition] = useTransition();

  function replace(next: Persona[]) {
    setPersonas(next);
    onPersonasChange?.(next);
  }

  function addStarter() {
    if (!canWrite || pending) return;
    startTransition(async () => {
      const res = await addStarterPersonas(slug);
      if (!res.ok) {
        setError(res.error);
        return;
      }
      setError(null);
      replace(res.personas);
    });
  }

  if (loadError && personas.length === 0 && !generating) {
    return (
      <section className="mt-0">
        <h2 className="font-display text-xl font-semibold tracking-tight">Personas</h2>
        <p className="mt-2 text-sm text-fail" role="alert">
          {loadError}
        </p>
      </section>
    );
  }

  if (personas.length === 0) {
    return (
      <section className="mt-0">
        <h2 className="font-display text-xl font-semibold tracking-tight">Personas</h2>
        {generating ? (
          <p className="mt-2 max-w-xl text-sm text-ink-2">
            Personas are being written from the bot profile. They’ll show up here when the
            analysis finishes.
          </p>
        ) : (
          <>
            <p className="mt-2 max-w-xl text-sm text-ink-2">
              No personas on this project yet. Analyze the bot to generate them, or add the
              starter set.
            </p>
            {error ? (
              <p className="mt-3 text-sm text-fail" role="alert">
                {error}
              </p>
            ) : null}
            {canWrite ? (
              <button
                type="button"
                onClick={addStarter}
                disabled={pending}
                className="mt-4 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
              >
                {pending ? "Adding…" : "Add starter personas"}
              </button>
            ) : (
              <p className="mt-4 text-sm text-ink-3">Ask a workspace member to add personas.</p>
            )}
          </>
        )}
      </section>
    );
  }

  return (
    <section className="mt-0">
      <h2 className="font-display text-xl font-semibold tracking-tight">Personas</h2>
      <p className="mt-2 max-w-xl text-sm text-ink-2">
        Enabled personas run in each round. Briefs go to the caller; expected is for
        validators only.
      </p>
      {error ? (
        <p className="mt-3 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
      <div className="mt-5">
        <PersonaReviewGrid
          initial={personas}
          readOnly={!canWrite}
          compact
          persist={
            canWrite
              ? {
                  setEnabled: async (id, enabled) => {
                    const res = await patchPersona(slug, id, { enabled });
                    if (!res.ok) return { ok: false, error: res.error };
                    return { ok: true, persona: res.persona };
                  },
                  saveBrief: async (id, brief) => {
                    const res = await patchPersona(slug, id, { brief });
                    if (!res.ok) {
                      const fieldMsg = res.fields?.brief;
                      return {
                        ok: false,
                        error: fieldMsg ? `Brief: ${fieldMsg}` : res.error,
                      };
                    }
                    return { ok: true, persona: res.persona };
                  },
                }
              : undefined
          }
        />
      </div>
    </section>
  );
}

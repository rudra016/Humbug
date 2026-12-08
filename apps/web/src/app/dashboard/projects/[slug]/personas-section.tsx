"use client";

import { useEffect, useRef, useState, useTransition } from "react";
import { PersonaReviewGrid } from "@/components/persona-review";
import type { Persona } from "@/lib/persona-types";
import {
  addStarterPersonas,
  patchPersona,
  rewriteLibraryPersonas,
} from "./actions";
import { PersonaLibraryModal } from "./persona-library-modal";
import { pollProjectPersonas } from "./poll-personas";

export function PersonasSection({
  slug,
  initial,
  canWrite,
  loadError,
  generating,
  onPersonasChange,
  whyByArchetype,
}: {
  slug: string;
  initial: Persona[];
  canWrite: boolean;
  loadError?: string;
  /** First analysis is still writing personas. */
  generating?: boolean;
  onPersonasChange?: (personas: Persona[]) => void;
  /** Why the bot analysis recommended each archetype. */
  whyByArchetype?: Record<string, string>;
}) {
  const [personas, setPersonas] = useState(initial);
  const [error, setError] = useState<string | null>(loadError ?? null);
  const [fields, setFields] = useState<Record<string, string> | null>(null);
  const [pending, startTransition] = useTransition();
  const [rewriteOpen, setRewriteOpen] = useState(false);
  const [status, setStatus] = useState<string | null>(null);
  const rewriteRef = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const el = rewriteRef.current;
    if (!el) return;
    if (rewriteOpen && !el.open) el.showModal();
    if (!rewriteOpen && el.open) el.close();
  }, [rewriteOpen]);

  useEffect(() => {
    const el = rewriteRef.current;
    if (!el) return;
    function onClose() {
      setRewriteOpen(false);
    }
    el.addEventListener("close", onClose);
    return () => el.removeEventListener("close", onClose);
  }, []);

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
      setFields(null);
      replace(res.personas);
    });
  }

  function confirmRewrite() {
    if (!canWrite || pending) return;
    startTransition(async () => {
      setFields(null);
      setError(null);
      setStatus("Queuing rewrite…");
      const baseline = new Map(
        personas.map((p) => [p.id, p.current_version] as const),
      );
      const res = await rewriteLibraryPersonas(slug);
      if (!res.ok) {
        setStatus(null);
        setFields(res.fields ?? null);
        setError(fieldMessage(res.fields) ?? res.error);
        setRewriteOpen(false);
        return;
      }
      setStatus("Rewriting briefs from the profile…");
      const polled = await pollProjectPersonas(slug, (list) =>
        list.some((p) => (baseline.get(p.id) ?? 0) < p.current_version),
      );
      setStatus(null);
      // Close before remount so the dialog backdrop is not left behind.
      setRewriteOpen(false);
      rewriteRef.current?.close();
      if (!polled.ok) {
        setError(polled.error || "Queued, but couldn’t refresh the list.");
        return;
      }
      replace(polled.personas);
    });
  }

  const projectFaces = personas.map((p) => Number(p.face));
  const actions = canWrite ? (
    <div className="mt-4 flex flex-wrap gap-2">
      <PersonaLibraryModal
        slug={slug}
        projectFaces={projectFaces}
        canWrite={canWrite}
        onAdded={(next) => {
          setError(null);
          setFields(null);
          replace(next);
        }}
        trigger={(open) => (
          <button
            type="button"
            onClick={open}
            disabled={pending || generating}
            className="rounded-control border border-line bg-paper px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
          >
            Browse library
          </button>
        )}
      />
      {personas.length > 0 ? (
        <button
          type="button"
          onClick={() => setRewriteOpen(true)}
          disabled={pending || generating}
          className="rounded-control border border-line bg-paper px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
        >
          Rewrite from profile
        </button>
      ) : null}
    </div>
  ) : null;

  const fieldAlerts =
    fields?.faces || fields?.profile || fields?.model || fields?.personas ? (
      <ul className="mt-3 space-y-1 text-sm text-fail" role="alert">
        {fields.faces ? <li>Faces: {fields.faces}</li> : null}
        {fields.personas ? <li>Personas: {fields.personas}</li> : null}
        {fields.profile ? <li>Profile: {fields.profile}</li> : null}
        {fields.model ? (
          <li>
            Model: {fields.model}{" "}
            <a
              href="/dashboard/settings"
              className="underline-offset-2 hover:underline"
            >
              Open Settings
            </a>
            .
          </li>
        ) : null}
      </ul>
    ) : error ? (
      <p className="mt-3 text-sm text-fail" role="alert">
        {error}
      </p>
    ) : null;

  const rewriteDialog = (
    <dialog
      ref={rewriteRef}
      className="fixed left-1/2 top-1/2 m-0 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
      onClick={(e) => {
        if (e.target === rewriteRef.current) setRewriteOpen(false);
      }}
    >
      <div className="p-5">
        <h2 className="font-display text-xl font-semibold tracking-tight">
          Rewrite from profile
        </h2>
        <p className="mt-2 text-sm text-ink-2">
          New versions of every library persona, written from the latest bot
          profile. Names and faces stay put; rounds keep the versions they pinned.
        </p>
        {status ? (
          <p className="mt-3 text-sm text-ink-2" role="status">
            {status}
          </p>
        ) : null}
        <div className="mt-5 flex items-center justify-end gap-2">
          <button
            type="button"
            onClick={() => {
              setRewriteOpen(false);
              rewriteRef.current?.close();
            }}
            className="rounded-control px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
          >
            {pending ? "Close" : "Cancel"}
          </button>
          <button
            type="button"
            onClick={confirmRewrite}
            disabled={pending}
            className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
          >
            {pending ? "Rewriting…" : "Rewrite"}
          </button>
        </div>
      </div>
    </dialog>
  );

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
              No personas on this project yet. Analyze the bot to generate them, browse the
              library, or add the starter set.
            </p>
            {fieldAlerts}
            {canWrite ? (
              <>
                {actions}
                <button
                  type="button"
                  onClick={addStarter}
                  disabled={pending}
                  className="mt-2 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
                >
                  {pending ? "Adding…" : "Add starter personas"}
                </button>
              </>
            ) : (
              <p className="mt-4 text-sm text-ink-3">Ask a workspace member to add personas.</p>
            )}
          </>
        )}
        {rewriteDialog}
      </section>
    );
  }

  return (
    <section className="mt-0">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div className="min-w-0">
          <h2 className="font-display text-xl font-semibold tracking-tight">Personas</h2>
          <p className="mt-2 max-w-xl text-sm text-ink-2">
            Enabled personas run in each round. Briefs go to the caller; expected is for
            validators only.
          </p>
        </div>
        {actions}
      </div>
      {fieldAlerts}
      {status ? (
        <p className="mt-3 text-sm text-ink-2" role="status">
          {status}
        </p>
      ) : null}
      <div className="mt-5">
        <PersonaReviewGrid
          key={personas.map((p) => `${p.id}:${p.current_version}`).join(",")}
          initial={personas}
          readOnly={!canWrite}
          compact
          whyByArchetype={whyByArchetype}
          onChange={replace}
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
      {rewriteDialog}
    </section>
  );
}

function fieldMessage(fields?: Record<string, string>): string | null {
  if (!fields) return null;
  const parts = Object.entries(fields).map(([k, v]) => `${k}: ${v}`);
  return parts.length ? parts.join(" · ") : null;
}

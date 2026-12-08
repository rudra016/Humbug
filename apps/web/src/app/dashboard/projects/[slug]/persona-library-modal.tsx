"use client";

import { useEffect, useRef, useState, useTransition, type ReactNode } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import type { LibraryPreset, Persona } from "@/lib/persona-types";
import { addLibraryPersonas, listPersonaLibrary } from "./actions";
import { pollProjectPersonas } from "./poll-personas";

export function PersonaLibraryModal({
  slug,
  projectFaces,
  canWrite,
  trigger,
  onAdded,
}: {
  slug: string;
  /** Faces already on the project — shown as added, not selectable. */
  projectFaces: number[];
  canWrite: boolean;
  trigger: (open: () => void) => ReactNode;
  onAdded: (personas: Persona[]) => void;
}) {
  const [open, setOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const abortRef = useRef<AbortController | null>(null);
  const [presets, setPresets] = useState<LibraryPreset[] | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<number>>(() => new Set());
  const [fields, setFields] = useState<Record<string, string> | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();
  const [status, setStatus] = useState<string | null>(null);

  const used = new Set(projectFaces);

  function resetLocal() {
    abortRef.current?.abort();
    abortRef.current = null;
    setSelected(new Set());
    setFields(null);
    setError(null);
    setStatus(null);
    setLoadError(null);
    setPresets(null);
  }

  function close() {
    abortRef.current?.abort();
    abortRef.current = null;
    setOpen(false);
    const el = dialogRef.current;
    if (el?.open) el.close();
  }

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    if (open && !el.open) el.showModal();
    if (!open && el.open) el.close();
  }, [open]);

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    function onClose() {
      abortRef.current?.abort();
      abortRef.current = null;
      setOpen(false);
      setSelected(new Set());
      setFields(null);
      setError(null);
      setStatus(null);
    }
    el.addEventListener("close", onClose);
    return () => el.removeEventListener("close", onClose);
  }, []);

  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    (async () => {
      const res = await listPersonaLibrary();
      if (cancelled) return;
      if (!res.ok) {
        setLoadError(res.error);
        setPresets([]);
        return;
      }
      setLoadError(null);
      setPresets(res.presets);
    })();
    return () => {
      cancelled = true;
    };
  }, [open]);

  function toggle(face: number) {
    if (used.has(face) || pending) return;
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(face)) next.delete(face);
      else next.add(face);
      return next;
    });
  }

  function add() {
    if (!canWrite || pending || selected.size === 0) return;
    const faces = [...selected].sort((a, b) => a - b);
    const abort = new AbortController();
    abortRef.current = abort;
    startTransition(async () => {
      setFields(null);
      setError(null);
      setStatus("Queuing…");
      const res = await addLibraryPersonas(slug, faces);
      if (abort.signal.aborted) return;
      if (!res.ok) {
        setStatus(null);
        setFields(res.fields ?? null);
        setError(fieldMessage(res.fields) ?? res.error);
        return;
      }
      setStatus("Writing briefs from the profile…");
      const want = new Set(faces);
      const polled = await pollProjectPersonas(
        slug,
        (list) => [...want].every((f) => list.some((p) => Number(p.face) === f)),
        { signal: abort.signal },
      );
      if (abort.signal.aborted) return;
      setStatus(null);
      if (!polled.ok) {
        setError(polled.error || "Queued, but couldn’t refresh the list.");
        return;
      }
      // Close before parent remounts PersonasSection (key change), or the
      // dialog backdrop is left stuck on the page.
      close();
      resetLocal();
      onAdded(polled.personas);
    });
  }

  return (
    <>
      {trigger(() => setOpen(true))}

      <dialog
        ref={dialogRef}
        className="fixed left-1/2 top-1/2 z-50 m-0 max-h-[min(90vh,44rem)] w-[calc(100%-2rem)] max-w-2xl -translate-x-1/2 -translate-y-1/2 flex-col rounded-card border border-line bg-card p-0 text-ink shadow-hairline open:flex backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) close();
        }}
      >
        <div className="shrink-0 border-b border-line px-5 py-4">
          <h2 className="font-display text-xl font-semibold tracking-tight">
            Persona library
          </h2>
          <p className="mt-1.5 text-sm text-ink-2">
            Pick presets to add. Briefs are written from this bot’s profile.
          </p>
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
          {loadError ? (
            <p className="text-sm text-fail" role="alert">
              {loadError}
            </p>
          ) : presets == null ? (
            <p className="text-sm text-ink-3">Loading…</p>
          ) : (
            <ul
              className="grid gap-2 sm:grid-cols-2"
              aria-label="Library presets"
            >
              {presets.map((preset) => {
                const already = used.has(preset.face);
                const on = selected.has(preset.face);
                return (
                  <li key={preset.face}>
                    <button
                      type="button"
                      disabled={already || pending}
                      onClick={() => toggle(preset.face)}
                      aria-pressed={on}
                      className={`flex w-full items-center gap-2.5 rounded-control border px-2.5 py-2 text-left transition-colors disabled:opacity-60 ${
                        already
                          ? "border-line bg-paper-sunk"
                          : on
                            ? "border-line-strong bg-paper"
                            : "border-line bg-card hover:border-line-strong"
                      }`}
                    >
                      <div className="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-[6px] bg-[#f4efe4]">
                        <PersonaFace
                          persona={preset.face as PersonaId}
                          size={40}
                          aria-label={preset.name}
                        />
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-[13px] font-medium text-ink">
                          {preset.name}
                        </p>
                        <p className="truncate text-[12px] text-ink-3">
                          {archetypeLabel(preset.archetype)}
                          <span> · </span>
                          {preset.gender}
                          <span> · </span>
                          <span className="tabular-nums">{preset.age}</span>
                        </p>
                      </div>
                      <span className="shrink-0 text-[11px] text-ink-3">
                        {already ? "Added" : on ? "Selected" : ""}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </div>

        <div className="shrink-0 border-t border-line px-5 py-4">
          {fields?.faces || fields?.profile || fields?.model ? (
            <ul className="mb-3 space-y-1 text-sm text-fail" role="alert">
              {fields.faces ? <li>Faces: {fields.faces}</li> : null}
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
            <p className="mb-3 text-sm text-fail" role="alert">
              {error}
            </p>
          ) : null}
          {status ? (
            <p className="mb-3 text-sm text-ink-2" role="status">
              {status}
            </p>
          ) : null}
          <div className="flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={close}
              className="rounded-control px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
            >
              {pending ? "Close" : "Cancel"}
            </button>
            <button
              type="button"
              onClick={add}
              disabled={!canWrite || pending || selected.size === 0}
              className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              {pending
                ? "Adding…"
                : selected.size === 0
                  ? "Add selected"
                  : `Add ${selected.size} selected`}
            </button>
          </div>
        </div>
      </dialog>
    </>
  );
}

function archetypeLabel(archetype: string): string {
  return archetype.replaceAll("_", " ");
}

function fieldMessage(fields?: Record<string, string>): string | null {
  if (!fields) return null;
  const parts = Object.entries(fields).map(([k, v]) => `${k}: ${v}`);
  return parts.length ? parts.join(" · ") : null;
}

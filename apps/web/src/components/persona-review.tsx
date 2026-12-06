"use client";

import { useEffect, useRef, useState, useTransition, type ReactNode } from "react";
import { PersonaFace } from "@humbug/faces";
import type { Persona } from "@/lib/persona-types";

export type PersonaPersist = {
  setEnabled: (id: string, enabled: boolean) => Promise<PersonaPersistResult>;
  saveBrief: (id: string, brief: string) => Promise<PersonaPersistResult>;
};

export type PersonaPersistResult =
  | { ok: true; persona: Persona }
  | { ok: false; error: string };

export function PersonaReviewGrid({
  initial,
  readOnly = false,
  persist,
  compact = false,
  whyByArchetype,
}: {
  initial: Persona[];
  readOnly?: boolean;
  /** When set, enable/disable and brief edits go through the API. */
  persist?: PersonaPersist;
  /** Project page: face, name, one-line brief; detail in a drawer. */
  compact?: boolean;
  /** Why the bot analysis recommended each archetype; shown in the drawer. */
  whyByArchetype?: Record<string, string>;
}) {
  const [personas, setPersonas] = useState(initial);
  const [error, setError] = useState<string | null>(null);
  const [openId, setOpenId] = useState<string | null>(null);

  function replace(next: Persona) {
    setPersonas((list) => list.map((p) => (p.id === next.id ? next : p)));
  }

  function updateLocal(id: string, next: Persona) {
    setPersonas((list) => list.map((p) => (p.id === id ? next : p)));
  }

  const openPersona = openId ? personas.find((p) => p.id === openId) : undefined;

  return (
    <div>
      {error ? (
        <p className="mb-3 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
      <ul
        className={`grid gap-3 ${compact ? "sm:grid-cols-2 xl:grid-cols-3" : "gap-4 sm:grid-cols-2"}`}
        aria-label="Personas"
      >
        {personas.map((p) => (
          <li key={p.id}>
            {compact ? (
              <PersonaCompactCard
                persona={p}
                readOnly={readOnly}
                onLocalChange={persist ? undefined : (next) => updateLocal(p.id, next)}
                persist={persist}
                onError={setError}
                onPersisted={(next) => {
                  setError(null);
                  replace(next);
                }}
                onOpen={() => setOpenId(p.id)}
              />
            ) : (
              <PersonaReviewCard
                persona={p}
                readOnly={readOnly}
                onLocalChange={persist ? undefined : (next) => updateLocal(p.id, next)}
                persist={persist}
                onError={setError}
                onPersisted={(next) => {
                  setError(null);
                  replace(next);
                }}
              />
            )}
          </li>
        ))}
      </ul>

      {compact && openPersona ? (
        <PersonaDetailDrawer
          key={`${openPersona.id}:${openPersona.current_version}`}
          persona={openPersona}
          why={whyByArchetype?.[openPersona.archetype]}
          readOnly={readOnly}
          persist={persist}
          onClose={() => setOpenId(null)}
          onError={setError}
          onPersisted={(next) => {
            setError(null);
            replace(next);
          }}
          onLocalChange={
            persist ? undefined : (next) => updateLocal(openPersona.id, next)
          }
        />
      ) : null}
    </div>
  );
}

function PersonaCompactCard({
  persona,
  readOnly,
  onLocalChange,
  persist,
  onPersisted,
  onError,
  onOpen,
}: {
  persona: Persona;
  readOnly: boolean;
  onLocalChange?: (next: Persona) => void;
  persist?: PersonaPersist;
  onPersisted?: (next: Persona) => void;
  onError?: (message: string | null) => void;
  onOpen: () => void;
}) {
  const [pending, startTransition] = useTransition();
  const oneLine =
    persona.version.brief.length > 90
      ? `${persona.version.brief.slice(0, 90).trimEnd()}…`
      : persona.version.brief;

  function toggleEnabled() {
    if (readOnly || pending) return;
    const enabled = !persona.enabled;
    if (persist) {
      startTransition(async () => {
        const res = await persist.setEnabled(persona.id, enabled);
        if (!res.ok) {
          onError?.(res.error);
          return;
        }
        onPersisted?.(res.persona);
      });
      return;
    }
    onLocalChange?.({ ...persona, enabled });
  }

  return (
    <article
      className={`flex h-full flex-col rounded-card border border-line bg-card p-4 shadow-hairline ${
        persona.enabled ? "" : "opacity-70"
      }`}
    >
      <div className="flex items-start gap-3">
        <div className="flex size-12 shrink-0 self-start items-center justify-center overflow-hidden rounded-[8px] bg-[#f4efe4]">
          <PersonaFace persona={persona.face} size={40} aria-label={persona.name} />
        </div>
        <div className="min-w-0 flex-1">
          <h2 className="font-display text-base font-semibold tracking-tight leading-snug">
            {persona.name}
          </h2>
          <p className="mt-0.5 text-[13px] text-ink-3">
            {persona.archetype.replaceAll("_", " ")}
          </p>
          <p className="mt-2 line-clamp-1 text-sm text-ink-2">{oneLine}</p>
        </div>
      </div>

      <div className="mt-3 flex flex-wrap items-center gap-2">
        {!readOnly ? (
          <button
            type="button"
            onClick={toggleEnabled}
            disabled={pending}
            className="rounded-control border border-line bg-paper px-2.5 py-1 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
          >
            {pending ? "Saving…" : persona.enabled ? "Disable" : "Enable"}
          </button>
        ) : (
          <Pill tone={persona.enabled ? "pass" : undefined}>
            {persona.enabled ? "Enabled" : "Disabled"}
          </Pill>
        )}
        <button
          type="button"
          onClick={onOpen}
          className="rounded-control border border-line bg-paper px-2.5 py-1 text-[13px] text-ink hover:bg-paper-sunk"
        >
          Details
        </button>
      </div>
    </article>
  );
}

function PersonaDetailDrawer({
  persona,
  why,
  readOnly,
  persist,
  onClose,
  onPersisted,
  onLocalChange,
  onError,
}: {
  persona: Persona;
  why?: string;
  readOnly: boolean;
  persist?: PersonaPersist;
  onClose: () => void;
  onPersisted?: (next: Persona) => void;
  onLocalChange?: (next: Persona) => void;
  onError?: (message: string | null) => void;
}) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(persona.version.brief);
  const [pending, startTransition] = useTransition();

  useEffect(() => {
    const el = dialogRef.current;
    if (!el) return;
    if (!el.open) el.showModal();
    function onCancel(e: Event) {
      e.preventDefault();
      onClose();
    }
    el.addEventListener("cancel", onCancel);
    return () => el.removeEventListener("cancel", onCancel);
  }, [onClose]);

  function saveEdit() {
    const brief = draft.trim();
    if (!brief || brief === persona.version.brief) {
      setEditing(false);
      return;
    }
    if (persist) {
      startTransition(async () => {
        const res = await persist.saveBrief(persona.id, brief);
        if (!res.ok) {
          onError?.(res.error);
          return;
        }
        onPersisted?.(res.persona);
        setEditing(false);
      });
      return;
    }
    onLocalChange?.({
      ...persona,
      current_version: persona.current_version + 1,
      version: {
        ...persona.version,
        version: persona.version.version + 1,
        brief,
        source: "edited",
        created_at: new Date().toISOString(),
      },
    });
    setEditing(false);
  }

  return (
    <dialog
      ref={dialogRef}
      className="fixed inset-y-0 right-0 m-0 ml-auto h-full max-h-none w-full max-w-md border-0 border-l border-line bg-card p-0 text-ink shadow-hairline open:flex open:flex-col backdrop:bg-ink/20"
      onClick={(e) => {
        if (e.target === dialogRef.current) onClose();
      }}
    >
      <div className="flex items-start gap-3 border-b border-line px-5 py-4">
        <div className="flex size-[72px] shrink-0 items-center justify-center overflow-hidden rounded-[10px] bg-[#f4efe4]">
          <PersonaFace persona={persona.face} size={72} aria-label={persona.name} />
        </div>
        <div className="min-w-0 flex-1">
          <h2 className="font-display text-xl font-semibold tracking-tight">{persona.name}</h2>
          <p className="mt-0.5 text-[13px] text-ink-3">
            {persona.archetype.replaceAll("_", " ")}
          </p>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <Pill>v{persona.current_version}</Pill>
            <Pill tone={persona.version.source === "edited" ? "warn" : undefined}>
              {persona.version.source === "edited" ? "Edited" : "Generated"}
            </Pill>
            <Pill tone={persona.enabled ? "pass" : undefined}>
              {persona.enabled ? "Enabled" : "Disabled"}
            </Pill>
          </div>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded-control border border-line bg-paper px-2.5 py-1 text-[13px] text-ink-2 hover:bg-paper-sunk"
        >
          Close
        </button>
      </div>

      <div className="flex-1 overflow-y-auto px-5 py-5">
        {why ? (
          <div className="mb-5">
            <p className="text-[13px] font-medium text-ink">Why this persona</p>
            <p className="mt-0.5 text-[12px] text-ink-3">From the bot analysis.</p>
            <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{why}</p>
          </div>
        ) : null}
        <p className="text-[13px] font-medium text-ink">Brief</p>
        {editing && !readOnly ? (
          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            rows={8}
            disabled={pending}
            className="mt-1.5 w-full resize-y rounded-control border border-line bg-paper px-3 py-2 text-sm leading-relaxed text-ink outline-none focus:border-line-strong disabled:opacity-60"
            aria-label="Edit brief"
          />
        ) : (
          <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{persona.version.brief}</p>
        )}

        {persona.version.expected ? (
          <div className="mt-5">
            <p className="text-[13px] font-medium text-ink">Expected</p>
            <p className="mt-0.5 text-[12px] text-ink-3">
              For validators only. The caller never sees this.
            </p>
            <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{persona.version.expected}</p>
          </div>
        ) : null}

        {persona.version.unknown_terms.length > 0 ? (
          <ul className="mt-5 flex flex-wrap gap-1.5" aria-label="Unknown terms">
            {persona.version.unknown_terms.map((term) => (
              <li
                key={term}
                className="rounded-control border border-line bg-paper px-1.5 py-0.5 font-mono text-[11px] text-ink-2"
              >
                {term}
              </li>
            ))}
          </ul>
        ) : null}
      </div>

      {!readOnly ? (
        <div className="flex flex-wrap gap-2 border-t border-line px-5 py-4">
          {editing ? (
            <>
              <button
                type="button"
                onClick={saveEdit}
                disabled={pending}
                className="rounded-control bg-accent px-2.5 py-1.5 text-[13px] font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
              >
                {pending ? "Saving…" : "Save"}
              </button>
              <button
                type="button"
                onClick={() => {
                  setDraft(persona.version.brief);
                  setEditing(false);
                }}
                disabled={pending}
                className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk disabled:opacity-60"
              >
                Cancel
              </button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => {
                setDraft(persona.version.brief);
                setEditing(true);
              }}
              className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink hover:bg-paper-sunk"
            >
              Edit brief
            </button>
          )}
        </div>
      ) : null}
    </dialog>
  );
}

function PersonaReviewCard({
  persona,
  readOnly,
  onLocalChange,
  persist,
  onPersisted,
  onError,
}: {
  persona: Persona;
  readOnly: boolean;
  onLocalChange?: (next: Persona) => void;
  persist?: PersonaPersist;
  onPersisted?: (next: Persona) => void;
  onError?: (message: string | null) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(persona.version.brief);
  const [pending, startTransition] = useTransition();

  const briefLong = persona.version.brief.length > 140;
  const shownBrief =
    !expanded && briefLong && !editing
      ? `${persona.version.brief.slice(0, 140).trimEnd()}…`
      : persona.version.brief;

  function toggleEnabled() {
    if (readOnly || pending) return;
    const enabled = !persona.enabled;
    if (persist) {
      startTransition(async () => {
        const res = await persist.setEnabled(persona.id, enabled);
        if (!res.ok) {
          onError?.(res.error);
          return;
        }
        onPersisted?.(res.persona);
      });
      return;
    }
    onLocalChange?.({ ...persona, enabled });
  }

  function saveEdit() {
    const brief = draft.trim();
    if (!brief || brief === persona.version.brief) {
      setEditing(false);
      return;
    }
    if (persist) {
      startTransition(async () => {
        const res = await persist.saveBrief(persona.id, brief);
        if (!res.ok) {
          onError?.(res.error);
          return;
        }
        onPersisted?.(res.persona);
        setEditing(false);
      });
      return;
    }
    onLocalChange?.({
      ...persona,
      current_version: persona.current_version + 1,
      version: {
        ...persona.version,
        version: persona.version.version + 1,
        brief,
        source: "edited",
        created_at: new Date().toISOString(),
      },
    });
    setEditing(false);
  }

  return (
    <article
      className={`flex h-full flex-col rounded-card border border-line bg-card p-5 shadow-hairline ${
        persona.enabled ? "" : "opacity-70"
      }`}
    >
      <div className="flex gap-3">
        <div className="flex size-[84px] shrink-0 items-center justify-center overflow-hidden rounded-[10px] bg-[#f4efe4]">
          <PersonaFace persona={persona.face} size={72} aria-label={persona.name} />
        </div>
        <div className="min-w-0 flex-1">
          <h2 className="font-display text-lg font-semibold tracking-tight leading-snug">
            {persona.name}
          </h2>
          <p className="mt-0.5 text-[13px] text-ink-3">
            {persona.archetype.replaceAll("_", " ")}
          </p>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <Pill>v{persona.current_version}</Pill>
            <Pill tone={persona.version.source === "edited" ? "warn" : undefined}>
              {persona.version.source === "edited" ? "Edited" : "Generated"}
            </Pill>
            <Pill tone={persona.enabled ? "pass" : undefined}>
              {persona.enabled ? "Enabled" : "Disabled"}
            </Pill>
          </div>
        </div>
      </div>

      <div className="mt-4 flex-1">
        <p className="text-[13px] font-medium text-ink">Brief</p>
        {editing ? (
          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            rows={5}
            disabled={pending}
            className="mt-1.5 w-full resize-y rounded-control border border-line bg-paper px-3 py-2 text-sm leading-relaxed text-ink outline-none focus:border-line-strong disabled:opacity-60"
            aria-label="Edit brief"
          />
        ) : (
          <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{shownBrief}</p>
        )}
        {!editing && briefLong ? (
          <button
            type="button"
            onClick={() => setExpanded((v) => !v)}
            className="mt-1 text-[12px] text-ink-3 underline-offset-2 hover:underline"
          >
            {expanded ? "Show less" : "Show more"}
          </button>
        ) : null}
      </div>

      {persona.version.expected ? (
        <div className="mt-4">
          <p className="text-[13px] font-medium text-ink">Expected</p>
          <p className="mt-0.5 text-[12px] text-ink-3">For validators only. The caller never sees this.</p>
          <p className="mt-1.5 text-sm leading-relaxed text-ink-2">{persona.version.expected}</p>
        </div>
      ) : null}

      {persona.version.unknown_terms.length > 0 ? (
        <ul className="mt-3 flex flex-wrap gap-1.5" aria-label="Unknown terms">
          {persona.version.unknown_terms.map((term) => (
            <li
              key={term}
              className="rounded-control border border-line bg-paper px-1.5 py-0.5 font-mono text-[11px] text-ink-2"
            >
              {term}
            </li>
          ))}
        </ul>
      ) : null}

      {!readOnly ? (
        <div className="mt-5 flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={toggleEnabled}
            disabled={pending}
            className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
          >
            {pending && !editing ? "Saving…" : persona.enabled ? "Disable" : "Enable"}
          </button>
          {editing ? (
            <>
              <button
                type="button"
                onClick={saveEdit}
                disabled={pending}
                className="rounded-control bg-accent px-2.5 py-1.5 text-[13px] font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
              >
                {pending ? "Saving…" : "Save"}
              </button>
              <button
                type="button"
                onClick={() => {
                  setDraft(persona.version.brief);
                  setEditing(false);
                }}
                disabled={pending}
                className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk disabled:opacity-60"
              >
                Cancel
              </button>
            </>
          ) : (
            <button
              type="button"
              onClick={() => {
                setDraft(persona.version.brief);
                setEditing(true);
                setExpanded(true);
              }}
              disabled={pending}
              className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
            >
              Edit brief
            </button>
          )}
        </div>
      ) : null}
    </article>
  );
}

function Pill({
  children,
  tone,
}: {
  children: ReactNode;
  tone?: "pass" | "warn";
}) {
  const color =
    tone === "pass" ? "text-pass" : tone === "warn" ? "text-warn" : "text-ink-2";
  return (
    <span
      className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium tabular-nums ${color}`}
    >
      {children}
    </span>
  );
}

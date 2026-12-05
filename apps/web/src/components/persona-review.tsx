"use client";

import { useState, type ReactNode } from "react";
import { PersonaFace } from "@humbug/faces";
import type { Persona } from "@/lib/persona-types";

export function PersonaReviewGrid({ initial }: { initial: Persona[] }) {
  const [personas, setPersonas] = useState(initial);

  function update(id: string, next: Persona) {
    setPersonas((list) => list.map((p) => (p.id === id ? next : p)));
  }

  return (
    <ul className="grid gap-4 sm:grid-cols-2" aria-label="Persona review">
      {personas.map((p) => (
        <li key={p.id}>
          <PersonaReviewCard persona={p} onChange={(next) => update(p.id, next)} />
        </li>
      ))}
    </ul>
  );
}

function PersonaReviewCard({
  persona,
  onChange,
}: {
  persona: Persona;
  onChange: (next: Persona) => void;
}) {
  const [expanded, setExpanded] = useState(false);
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(persona.version.brief);

  const briefLong = persona.version.brief.length > 140;
  const shownBrief =
    !expanded && briefLong && !editing
      ? `${persona.version.brief.slice(0, 140).trimEnd()}…`
      : persona.version.brief;

  function toggleEnabled() {
    onChange({ ...persona, enabled: !persona.enabled });
  }

  function startEdit() {
    setDraft(persona.version.brief);
    setEditing(true);
    setExpanded(true);
  }

  function cancelEdit() {
    setDraft(persona.version.brief);
    setEditing(false);
  }

  function saveEdit() {
    const brief = draft.trim();
    if (!brief || brief === persona.version.brief) {
      setEditing(false);
      return;
    }
    onChange({
      ...persona,
      current_version: persona.current_version + 1,
      version: {
        ...persona.version,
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
        <div className="shrink-0 rounded-[10px] bg-[#f4efe4] p-1.5">
          <PersonaFace persona={persona.face} size={72} aria-label={persona.name} />
        </div>
        <div className="min-w-0 flex-1">
          <h2 className="font-display text-lg font-semibold tracking-tight leading-snug">
            {persona.name}
          </h2>
          <p className="mt-0.5 text-[13px] text-ink-3">{persona.archetype.replaceAll("_", " ")}</p>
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
        {editing ? (
          <textarea
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            rows={5}
            className="w-full resize-y rounded-control border border-line bg-paper px-3 py-2 text-sm leading-relaxed text-ink outline-none focus:border-line-strong"
            aria-label="Edit brief"
          />
        ) : (
          <p className="text-sm leading-relaxed text-ink-2">{shownBrief}</p>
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

      <div className="mt-5 flex flex-wrap items-center gap-2">
        <button
          type="button"
          onClick={toggleEnabled}
          className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink hover:bg-paper-sunk"
        >
          {persona.enabled ? "Disable" : "Enable"}
        </button>

        {editing ? (
          <>
            <button
              type="button"
              onClick={saveEdit}
              className="rounded-control bg-accent px-2.5 py-1.5 text-[13px] font-medium text-accent-ink hover:bg-accent-hover"
            >
              Save
            </button>
            <button
              type="button"
              onClick={cancelEdit}
              className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk"
            >
              Cancel
            </button>
          </>
        ) : (
          <button
            type="button"
            onClick={startEdit}
            className="rounded-control border border-line bg-paper px-2.5 py-1.5 text-[13px] text-ink hover:bg-paper-sunk"
          >
            Edit brief
          </button>
        )}

        <button
          type="button"
          disabled
          title="Coming soon"
          className="ml-auto rounded-control bg-paper-sunk px-2.5 py-1.5 text-[13px] font-medium text-ink-3"
        >
          Regenerate
        </button>
      </div>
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
    <span className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium tabular-nums ${color}`}>
      {children}
    </span>
  );
}

"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import type { Hint, SectionId } from "./section-hints";

/**
 * The project page shows one section at a time, picked from a sidebar.
 * Every panel stays mounted (only hidden), so polling and edits in one
 * section survive a visit to another. The section is mirrored to
 * `?section=` so a link can open the page on it.
 */

const GROUPS: { label: string; items: { id: SectionId; label: string }[] }[] = [
  { label: "Testing", items: [{ id: "rounds", label: "Rounds" }] },
  {
    label: "Setup",
    items: [
      { id: "bot", label: "Bot" },
      { id: "analysis", label: "Bot analysis" },
      { id: "personas", label: "Personas" },
    ],
  },
];

type ShellContext = {
  current: SectionId;
  select: (id: SectionId) => void;
  setHint: (id: SectionId, hint: Hint) => void;
};

const Ctx = createContext<ShellContext | null>(null);

function useShell(): ShellContext {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("ProjectShell is missing");
  return ctx;
}

/** Lets a section update its own sidebar hint when its state changes. */
export function useSectionHint() {
  return useShell().setHint;
}

export function ProjectShell({
  initialSection,
  initialHints,
  children,
}: {
  initialSection: SectionId;
  initialHints: Record<SectionId, Hint>;
  children: ReactNode;
}) {
  const [current, setCurrent] = useState<SectionId>(initialSection);
  const [hints, setHints] = useState(initialHints);

  const select = useCallback((id: SectionId) => {
    setCurrent(id);
    const url = new URL(window.location.href);
    if (id === "rounds") url.searchParams.delete("section");
    else url.searchParams.set("section", id);
    window.history.replaceState(null, "", url);
  }, []);

  const setHint = useCallback((id: SectionId, hint: Hint) => {
    setHints((prev) =>
      prev[id].text === hint.text && prev[id].warn === hint.warn
        ? prev
        : { ...prev, [id]: hint },
    );
  }, []);

  const value = useMemo(() => ({ current, select, setHint }), [current, select, setHint]);

  return (
    <Ctx.Provider value={value}>
      <div className="mt-8 grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[13.5rem_minmax(0,1fr)] lg:items-start lg:gap-12">
        <nav aria-label="Project sections" className="min-w-0 lg:sticky lg:top-6">
          {/* Phones and tablets: one scrollable row. */}
          <ul className="-mx-1 flex gap-1 overflow-x-auto px-1 pb-1 lg:hidden">
            {GROUPS.flatMap((g) => g.items).map((item) => (
              <li key={item.id} className="shrink-0">
                <NavButton
                  item={item}
                  hint={hints[item.id]}
                  active={current === item.id}
                  onSelect={select}
                  compact
                />
              </li>
            ))}
          </ul>

          {/* Desktop: grouped list. */}
          <div className="hidden space-y-6 lg:block">
            {GROUPS.map((group) => (
              <div key={group.label}>
                <p className="px-2.5 text-[12px] font-medium text-ink-3">{group.label}</p>
                <ul className="mt-1.5 space-y-0.5">
                  {group.items.map((item) => (
                    <li key={item.id}>
                      <NavButton
                        item={item}
                        hint={hints[item.id]}
                        active={current === item.id}
                        onSelect={select}
                      />
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </nav>

        <div className="min-w-0">{children}</div>
      </div>
    </Ctx.Provider>
  );
}

function NavButton({
  item,
  hint,
  active,
  onSelect,
  compact = false,
}: {
  item: { id: SectionId; label: string };
  hint: Hint;
  active: boolean;
  onSelect: (id: SectionId) => void;
  compact?: boolean;
}) {
  const hintClass = hint.warn ? "text-warn" : "text-ink-3";
  return (
    <button
      type="button"
      onClick={() => onSelect(item.id)}
      aria-current={active ? "page" : undefined}
      className={`flex w-full items-baseline gap-3 rounded-control text-left text-sm ${
        compact ? "px-3 py-1.5" : "px-2.5 py-2"
      } ${
        active
          ? "bg-paper-sunk font-medium text-ink"
          : "text-ink-2 hover:bg-paper-sunk/60 hover:text-ink"
      }`}
    >
      <span className="whitespace-nowrap">{item.label}</span>
      {/* Phones show only the hints that ask for attention. */}
      {hint.text && (!compact || hint.warn) ? (
        <span
          className={`ml-auto truncate text-[12px] font-normal tabular-nums ${hintClass}`}
        >
          {hint.text}
        </span>
      ) : null}
    </button>
  );
}

/** One section's content; hidden unless it is the current section. */
export function Panel({ id, children }: { id: SectionId; children: ReactNode }) {
  const { current } = useShell();
  return (
    <div id={`section-${id}`} hidden={current !== id}>
      {children}
    </div>
  );
}

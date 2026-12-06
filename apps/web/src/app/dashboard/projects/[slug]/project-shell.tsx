"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { ArrowRight } from "lucide-react";
import { hintFor, type Hint, type Progress, type SectionId } from "./section-hints";

/**
 * The project page shows one section at a time, picked from a sidebar listed in
 * setup order: Bot, Bot analysis, Personas, Rounds, Issues, then Coding agent.
 * Every panel stays mounted (only hidden), so polling and edits in one section
 * survive a visit to another. The section is mirrored to `?section=` so a link
 * can open it.
 */

const ITEMS: { id: SectionId; label: string }[] = [
  { id: "bot", label: "Bot" },
  { id: "analysis", label: "Bot analysis" },
  { id: "personas", label: "Personas" },
  { id: "rounds", label: "Rounds" },
  { id: "issues", label: "Issues" },
  { id: "agent", label: "Coding agent" },
];

/** Something the next section should do on arrival. */
export type Intent = "new-round" | null;

type ShellContext = {
  current: SectionId;
  select: (id: SectionId, intent?: Intent) => void;
  progress: Progress;
  updateProgress: (patch: Partial<Progress>) => void;
  intent: Intent;
  clearIntent: () => void;
};

const Ctx = createContext<ShellContext | null>(null);

export function useShell(): ShellContext {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("ProjectShell is missing");
  return ctx;
}

export function ProjectShell({
  initialSection,
  initialProgress,
  children,
}: {
  initialSection: SectionId;
  initialProgress: Progress;
  children: ReactNode;
}) {
  const [current, setCurrent] = useState<SectionId>(initialSection);
  const [progress, setProgress] = useState(initialProgress);
  const [intent, setIntent] = useState<Intent>(null);
  // Soft navigations (e.g. round → ?section=issues) reuse this client tree;
  // useState only took the first initialSection. When the server resolves a
  // new section from the URL, adopt it during render (hb-115). Sidebar clicks
  // use select() + replaceState and leave this prop alone.
  const [sectionFromUrl, setSectionFromUrl] = useState(initialSection);
  if (initialSection !== sectionFromUrl) {
    setSectionFromUrl(initialSection);
    setCurrent(initialSection);
  }

  const select = useCallback((id: SectionId, next: Intent = null) => {
    setCurrent(id);
    setIntent(next);
    const url = new URL(window.location.href);
    url.searchParams.set("section", id);
    window.history.replaceState(null, "", url);
    // Sections differ in length: start each one from the top.
    window.scrollTo({ top: 0 });
  }, []);

  const updateProgress = useCallback((patch: Partial<Progress>) => {
    setProgress((prev) => {
      const keys = Object.keys(patch) as (keyof Progress)[];
      return keys.every((k) => prev[k] === patch[k]) ? prev : { ...prev, ...patch };
    });
  }, []);

  const clearIntent = useCallback(() => setIntent(null), []);

  const value = useMemo(
    () => ({ current, select, progress, updateProgress, intent, clearIntent }),
    [current, select, progress, updateProgress, intent, clearIntent],
  );

  return (
    <Ctx.Provider value={value}>
      <div className="mt-8 grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[13.5rem_minmax(0,1fr)] lg:items-start lg:gap-12">
        <nav aria-label="Project sections" className="min-w-0 lg:sticky lg:top-6">
          {/* Phones and tablets: one scrollable row. */}
          <ul className="-mx-1 flex gap-1 overflow-x-auto px-1 pb-1 lg:hidden">
            {ITEMS.map((item) => (
              <li key={item.id} className="shrink-0">
                <NavButton
                  item={item}
                  hint={hintFor(item.id, progress)}
                  active={current === item.id}
                  onSelect={select}
                  compact
                />
              </li>
            ))}
          </ul>

          {/* Desktop: the list in setup order. */}
          <ul className="hidden space-y-0.5 lg:block">
            {ITEMS.map((item) => (
              <li key={item.id}>
                <NavButton
                  item={item}
                  hint={hintFor(item.id, progress)}
                  active={current === item.id}
                  onSelect={select}
                />
              </li>
            ))}
          </ul>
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

/** The one next action at the end of a finished step. */
export function NextStep({
  to,
  intent = null,
  children,
}: {
  to: SectionId;
  intent?: Intent;
  children: ReactNode;
}) {
  const { select } = useShell();
  return (
    <div className="mt-8">
      <button
        type="button"
        onClick={() => select(to, intent)}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-card px-3.5 py-2 text-sm font-medium text-ink shadow-hairline hover:bg-paper-sunk"
      >
        {children}
        <ArrowRight className="size-4" aria-hidden />
      </button>
    </div>
  );
}

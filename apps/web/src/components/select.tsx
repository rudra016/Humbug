"use client";

import {
  useEffect,
  useId,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
import { ChevronDown } from "lucide-react";

export type SelectOption = {
  value: string;
  label: ReactNode;
  disabled?: boolean;
};

type SelectProps = {
  id?: string;
  name?: string;
  options: SelectOption[];
  value?: string;
  defaultValue?: string;
  onChange?: (value: string) => void;
  disabled?: boolean;
  className?: string;
  "aria-labelledby"?: string;
};

/** Custom listbox styled like other Humbug controls (no OS-native select chrome). */
export function Select({
  id,
  name,
  options,
  value: valueProp,
  defaultValue,
  onChange,
  disabled = false,
  className = "",
  "aria-labelledby": ariaLabelledBy,
}: SelectProps) {
  const autoId = useId();
  const triggerId = id ?? autoId;
  const listId = `${triggerId}-list`;
  const rootRef = useRef<HTMLDivElement>(null);

  const controlled = valueProp !== undefined;
  const [uncontrolled, setUncontrolled] = useState(
    () => defaultValue ?? firstEnabled(options)?.value ?? "",
  );
  const value = controlled ? valueProp : uncontrolled;

  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(() => indexForValue(options, value));

  const selected = options.find((o) => o.value === value) ?? firstEnabled(options);
  const selectedLabel = selected?.label ?? "";

  useEffect(() => {
    if (!open) return;
    function onPointerDown(e: MouseEvent) {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false);
    }
    function onKey(e: globalThis.KeyboardEvent) {
      if (e.key === "Escape") setOpen(false);
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  function openMenu() {
    setActiveIndex(indexForValue(options, value));
    setOpen(true);
  }

  function commit(next: string) {
    if (!controlled) setUncontrolled(next);
    onChange?.(next);
    setOpen(false);
  }

  function moveActive(delta: number) {
    if (options.length === 0) return;
    let i = activeIndex;
    for (let n = 0; n < options.length; n++) {
      i = (i + delta + options.length) % options.length;
      if (!options[i]?.disabled) {
        setActiveIndex(i);
        return;
      }
    }
  }

  function onTriggerKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    if (disabled) return;
    if (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      openMenu();
    }
  }

  function onListKeyDown(e: KeyboardEvent<HTMLUListElement>) {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      moveActive(1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      moveActive(-1);
    } else if (e.key === "Home") {
      e.preventDefault();
      const first = options.findIndex((o) => !o.disabled);
      if (first >= 0) setActiveIndex(first);
    } else if (e.key === "End") {
      e.preventDefault();
      for (let i = options.length - 1; i >= 0; i--) {
        if (!options[i]?.disabled) {
          setActiveIndex(i);
          return;
        }
      }
    } else if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      const opt = options[activeIndex];
      if (opt && !opt.disabled) commit(opt.value);
    } else if (e.key === "Tab") {
      setOpen(false);
    }
  }

  return (
    <div ref={rootRef} className="relative">
      {name ? <input type="hidden" name={name} value={value} /> : null}
      <button
        type="button"
        id={triggerId}
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        aria-labelledby={ariaLabelledBy}
        onClick={() => {
          if (disabled) return;
          if (open) setOpen(false);
          else openMenu();
        }}
        onKeyDown={onTriggerKeyDown}
        className={`flex w-full items-center gap-2 rounded-control border border-line bg-paper py-2 pl-3 pr-2.5 text-left text-sm text-ink outline-none focus:border-line-strong disabled:opacity-60 ${className}`}
      >
        <span className="min-w-0 flex-1 truncate">{selectedLabel}</span>
        <ChevronDown
          aria-hidden
          className={`size-4 shrink-0 text-ink-3 transition-transform ${open ? "rotate-180" : ""}`}
          strokeWidth={1.75}
        />
      </button>

      {open ? (
        <ul
          ref={(el) => {
            el?.focus({ preventScroll: true });
          }}
          id={listId}
          role="listbox"
          tabIndex={-1}
          aria-labelledby={triggerId}
          aria-activedescendant={
            activeIndex >= 0 ? `${listId}-opt-${activeIndex}` : undefined
          }
          onKeyDown={onListKeyDown}
          className="absolute left-0 right-0 z-30 mt-1 max-h-60 overflow-auto rounded-control border border-line bg-card py-1 shadow-hairline outline-none"
        >
          {options.map((opt, i) => {
            const selectedNow = opt.value === value;
            const active = i === activeIndex;
            return (
              <li
                key={`${opt.value}:${i}`}
                id={`${listId}-opt-${i}`}
                role="option"
                aria-selected={selectedNow}
                aria-disabled={opt.disabled || undefined}
                className={`cursor-pointer px-3 py-2 text-sm ${
                  opt.disabled
                    ? "cursor-not-allowed text-ink-3 opacity-60"
                    : active
                      ? "bg-paper-sunk text-ink"
                      : selectedNow
                        ? "text-ink"
                        : "text-ink-2 hover:bg-paper-sunk hover:text-ink"
                }`}
                onMouseEnter={() => {
                  if (!opt.disabled) setActiveIndex(i);
                }}
                onMouseDown={(e) => {
                  // Keep focus on the list; avoid blur-before-click.
                  e.preventDefault();
                }}
                onClick={() => {
                  if (!opt.disabled) commit(opt.value);
                }}
              >
                {opt.label}
              </li>
            );
          })}
        </ul>
      ) : null}
    </div>
  );
}

function firstEnabled(options: SelectOption[]): SelectOption | undefined {
  return options.find((o) => !o.disabled) ?? options[0];
}

function indexForValue(options: SelectOption[], value: string): number {
  const i = options.findIndex((o) => o.value === value && !o.disabled);
  if (i >= 0) return i;
  const first = options.findIndex((o) => !o.disabled);
  return first >= 0 ? first : 0;
}

"use client";

import { useEffect, useRef, useState, useActionState, type ComponentProps } from "react";
import { Plus } from "lucide-react";
import { createProject, type CreateProjectState } from "./actions";

const initial: CreateProjectState = {};

export function NewProjectModal() {
  const [open, setOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [state, action, pending] = useActionState(createProject, initial);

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
      setOpen(false);
    }
    el.addEventListener("close", onClose);
    return () => el.removeEventListener("close", onClose);
  }, []);

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover"
      >
        <Plus className="size-4 shrink-0" aria-hidden />
        New project
      </button>

      <dialog
        ref={dialogRef}
        className="w-full max-w-md rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) setOpen(false);
        }}
      >
        <form action={action} className="p-5">
          <h2 className="font-display text-xl font-semibold tracking-tight">
            Point Humbug at a bot
          </h2>
          <p className="mt-2 text-sm text-ink-2">
            Name the project and give the HTTP endpoint Humbug should call each turn.
          </p>

          <div className="mt-5 space-y-4">
            <Field
              label="Name"
              name="name"
              placeholder="Support Bot (EU)"
              defaultValue={state.values?.name}
              error={state.fields?.name}
              autoComplete="off"
              autoFocus
            />
            <Field
              label="Bot endpoint URL"
              name="url"
              placeholder="https://example.com/chat"
              defaultValue={state.values?.url}
              error={state.fields?.url}
              inputMode="url"
            />
          </div>

          {state.error && !state.fields?.name && !state.fields?.url ? (
            <p className="mt-3 text-sm text-fail" role="alert">
              {state.error}
            </p>
          ) : null}

          <div className="mt-5 flex items-center justify-end gap-2">
            <button
              type="button"
              onClick={() => setOpen(false)}
              className="rounded-control px-3.5 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={pending}
              className="rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              {pending ? "Creating…" : "Create project"}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}

function Field({
  label,
  name,
  error,
  ...input
}: {
  label: string;
  name: string;
  error?: string;
} & ComponentProps<"input">) {
  const id = `project-${name}`;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
      </label>
      <input
        id={id}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong"
        {...input}
      />
      {error ? (
        <p id={`${id}-error`} className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

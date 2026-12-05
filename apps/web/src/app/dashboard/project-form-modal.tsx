"use client";

import {
  useEffect,
  useRef,
  useState,
  useActionState,
  type ComponentProps,
  type ReactNode,
} from "react";
import { createProject, updateProject, type ProjectFormState } from "./actions";

const initial: ProjectFormState = {};

type Mode =
  | { kind: "create" }
  | {
      kind: "edit";
      slug: string;
      name: string;
      url: string;
      adapter: "http" | "chat_completions" | "command";
    };

export function ProjectFormModal({
  mode,
  trigger,
  title,
  description,
  submitLabel,
  pendingLabel,
}: {
  mode: Mode;
  trigger: (open: () => void) => ReactNode;
  title: string;
  description: string;
  submitLabel: string;
  pendingLabel: string;
}) {
  const [open, setOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const action = mode.kind === "create" ? createProject : updateProject;
  const [state, formAction, pending] = useActionState(action, initial);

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

  const defaults =
    mode.kind === "edit"
      ? {
          name: state.values?.name ?? mode.name,
          url: state.values?.url ?? mode.url,
        }
      : {
          name: state.values?.name,
          url: state.values?.url,
        };

  const urlLabel = mode.kind === "edit" && mode.adapter === "command" ? "Command" : "Bot endpoint URL";
  const urlPlaceholder =
    mode.kind === "edit" && mode.adapter === "command"
      ? "python bot.py"
      : "https://example.com/chat";
  const idPrefix = mode.kind === "edit" ? `edit-${mode.slug}` : "create";

  return (
    <>
      {trigger(() => setOpen(true))}

      <dialog
        ref={dialogRef}
        className="fixed left-1/2 top-1/2 m-0 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) setOpen(false);
        }}
      >
        <form action={formAction} className="p-5">
          {mode.kind === "edit" ? (
            <>
              <input type="hidden" name="slug" value={mode.slug} />
              <input type="hidden" name="adapter" value={mode.adapter} />
            </>
          ) : null}

          <h2 className="font-display text-xl font-semibold tracking-tight">{title}</h2>
          <p className="mt-2 text-sm text-ink-2">{description}</p>

          <div className="mt-5 space-y-4">
            <Field
              idPrefix={idPrefix}
              label="Name"
              name="name"
              placeholder="Support Bot (EU)"
              defaultValue={defaults.name}
              error={state.fields?.name}
              autoComplete="off"
              autoFocus
            />
            <Field
              idPrefix={idPrefix}
              label={urlLabel}
              name="url"
              placeholder={urlPlaceholder}
              defaultValue={defaults.url}
              error={state.fields?.url}
              inputMode={mode.kind === "edit" && mode.adapter === "command" ? undefined : "url"}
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
              {pending ? pendingLabel : submitLabel}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}

function Field({
  idPrefix,
  label,
  name,
  error,
  ...input
}: {
  idPrefix: string;
  label: string;
  name: string;
  error?: string;
} & Omit<ComponentProps<"input">, "id" | "name">) {
  const id = `project-${idPrefix}-${name}`;
  return (
    <div>
      <label htmlFor={id} className="block text-sm font-medium text-ink">
        {label}
      </label>
      <input
        {...input}
        id={id}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        className="mt-1.5 w-full rounded-control border border-line bg-paper px-3 py-2 text-sm text-ink outline-none placeholder:text-ink-3 focus:border-line-strong"
      />
      {error ? (
        <p id={`${id}-error`} className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

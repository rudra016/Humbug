"use client";

import { useActionState, type ComponentProps } from "react";
import { createProject, type CreateProjectState } from "./actions";

const initial: CreateProjectState = {};

export function CreateProjectForm() {
  const [state, action, pending] = useActionState(createProject, initial);

  return (
    <form action={action} className="mt-8 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline">
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">New project</p>
      <h2 className="mt-2 font-display text-xl font-semibold tracking-tight">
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

      <button
        type="submit"
        disabled={pending}
        className="mt-5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
      >
        {pending ? "Creating…" : "Create project"}
      </button>
    </form>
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

"use client";

import { useEffect, useRef, useState, useActionState, type ReactNode } from "react";
import { Pencil, Trash2 } from "lucide-react";
import type { Project } from "@/lib/api-types";
import { EDIT_BOT_AUTH_EVENT } from "@/lib/edit-bot-auth";
import { ProjectFormModal } from "./project-form-modal";
import { deleteProject, type DeleteProjectState } from "./actions";

const deleteInitial: DeleteProjectState = {};

function projectUrl(project: Project): string {
  const cfg = project.bot_config;
  if (cfg.type === "command") return String(cfg.command ?? "");
  return String(cfg.url ?? "");
}

function projectAdapter(
  project: Project,
): "http" | "chat_completions" | "websocket" | "command" {
  if (project.bot_config.type === "chat_completions") return "chat_completions";
  if (project.bot_config.type === "websocket") return "websocket";
  if (project.bot_config.type === "command") return "command";
  return "http";
}

export function EditProjectButton({
  project,
  variant = "icon",
  setSecrets = [],
  canManageSecrets = false,
}: {
  project: Project;
  variant?: "icon" | "text";
  /** Bot secret names already stored (values never shown). */
  setSecrets?: string[];
  canManageSecrets?: boolean;
}) {
  const openRef = useRef<(() => void) | null>(null);

  useEffect(() => {
    function onEditAuth() {
      openRef.current?.();
      // Let the dialog paint, then scroll to Authentication.
      window.setTimeout(() => {
        document.getElementById("edit-bot-authentication")?.scrollIntoView({
          block: "nearest",
          behavior: "smooth",
        });
      }, 50);
    }
    window.addEventListener(EDIT_BOT_AUTH_EVENT, onEditAuth);
    return () => window.removeEventListener(EDIT_BOT_AUTH_EVENT, onEditAuth);
  }, []);

  return (
    <ProjectFormModal
      mode={{
        kind: "edit",
        slug: project.slug,
        name: project.name,
        url: projectUrl(project),
        adapter: projectAdapter(project),
        botConfig: { ...(project.bot_config as Record<string, unknown>) },
        setSecrets,
        canManageSecrets,
      }}
      title="Edit bot"
      description="Update the name, HTTP or WebSocket endpoint and authentication. The slug stays the same; other bot config (templates, response paths) is kept. The next round uses the new config."
      submitLabel="Save changes"
      pendingLabel="Saving…"
      trigger={(open) => {
        openRef.current = open;
        return variant === "text" ? (
          <button
            type="button"
            onClick={open}
            className="inline-flex items-center gap-1.5 rounded-control px-2.5 py-1.5 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink"
          >
            <Pencil className="size-3.5 shrink-0" aria-hidden />
            Edit
          </button>
        ) : (
          <button
            type="button"
            onClick={open}
            aria-label={`Edit ${project.name}`}
            title="Edit"
            className="inline-flex size-8 items-center justify-center rounded-control text-ink-2 hover:bg-paper-sunk hover:text-ink"
          >
            <Pencil className="size-4" aria-hidden />
          </button>
        );
      }}
    />
  );
}

export function DeleteProjectButton({
  project,
  variant = "icon",
}: {
  project: Project;
  variant?: "icon" | "text";
}) {
  const [open, setOpen] = useState(false);
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [state, action, pending] = useActionState(deleteProject, deleteInitial);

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

  const trigger: ReactNode =
    variant === "text" ? (
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="inline-flex items-center gap-1.5 rounded-control px-2.5 py-1.5 text-sm text-fail hover:bg-paper-sunk"
      >
        <Trash2 className="size-3.5 shrink-0" aria-hidden />
        Delete
      </button>
    ) : (
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={`Delete ${project.name}`}
        title="Delete"
        className="inline-flex size-8 items-center justify-center rounded-control text-ink-2 hover:bg-paper-sunk hover:text-fail"
      >
        <Trash2 className="size-4" aria-hidden />
      </button>
    );

  return (
    <>
      {trigger}
      <dialog
        ref={dialogRef}
        className="fixed left-1/2 top-1/2 m-0 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-card border border-line bg-card p-0 text-ink shadow-hairline backdrop:bg-ink/20"
        onClick={(e) => {
          if (e.target === dialogRef.current) setOpen(false);
        }}
      >
        <form action={action} className="p-5">
          <input type="hidden" name="slug" value={project.slug} />
          <h2 className="font-display text-xl font-semibold tracking-tight">
            Delete {project.name}?
          </h2>
          <p className="mt-2 text-sm text-ink-2">
            This permanently removes the project with its personas, rounds, runs and
            scores, and cancels any queued runs. Cancel a running round first if
            delete is blocked.
          </p>

          {state.error ? (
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
              className="rounded-control border border-fail px-3.5 py-2 text-sm font-medium text-fail hover:bg-paper-sunk disabled:opacity-60"
            >
              {pending ? "Deleting…" : "Delete project"}
            </button>
          </div>
        </form>
      </dialog>
    </>
  );
}

export function ProjectRowActions({
  project,
  canWrite,
  canDelete,
}: {
  project: Project;
  canWrite: boolean;
  canDelete: boolean;
}) {
  if (!canWrite && !canDelete) return null;
  return (
    <div className="flex items-center justify-end gap-0.5">
      {canWrite ? <EditProjectButton project={project} /> : null}
      {canDelete ? <DeleteProjectButton project={project} /> : null}
    </div>
  );
}

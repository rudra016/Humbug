"use client";

import { Plus } from "lucide-react";
import { ProjectFormModal } from "./project-form-modal";

export function NewProjectModal() {
  return (
    <ProjectFormModal
      mode={{ kind: "create" }}
      title="Point Humbug at a bot"
      description="Name the project, give the HTTP endpoint, and set up authentication if the bot needs a sign-in or API key before the first check."
      submitLabel="Create project"
      pendingLabel="Creating…"
      trigger={(open) => (
        <button
          type="button"
          onClick={open}
          className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover"
        >
          <Plus className="size-4 shrink-0" aria-hidden />
          New project
        </button>
      )}
    />
  );
}

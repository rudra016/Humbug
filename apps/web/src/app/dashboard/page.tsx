import { Suspense } from "react";
import { apiGet, type Me, type ProjectList } from "@/lib/api";
import { WorkspaceSetup } from "./workspace-setup";
import { ProjectsTable } from "./projects-table";
import { NewProjectModal } from "./new-project-modal";

export default function DashboardPage() {
  return (
    <>
      <h1 className="font-display text-3xl font-semibold tracking-tight">Projects</h1>

      <Suspense fallback={<DashboardSkeleton />}>
        <DashboardBody />
      </Suspense>
    </>
  );
}

async function DashboardBody() {
  // Both at once, one round trip; projects is ignored without a workspace.
  const [me, list] = await Promise.all([apiGet<Me>("/v1/me"), apiGet<ProjectList>("/v1/projects")]);

  if (!me.ok) {
    return (
      <p className="mt-2 max-w-xl text-sm text-ink-2">
        Couldn’t reach the API
        {me.status ? ` (error ${me.status})` : ""}.
        {me.error ? ` ${me.error}` : ""}
      </p>
    );
  }

  const { workspace } = me.data;

  if (!workspace) {
    return (
      <>
        <p className="mt-2 max-w-xl text-ink-2">
          Choose a workspace before creating projects.
        </p>
        <WorkspaceSetup />
      </>
    );
  }

  if (!list.ok) {
    return (
      <p className="mt-2 max-w-xl text-sm text-ink-2">
        Connected to {workspace.name}, but projects could not be loaded
        {list.status ? ` (error ${list.status})` : ""}.
        {list.error ? ` ${list.error}` : ""}
      </p>
    );
  }

  const projects = list.data.projects;
  const canWrite =
    workspace.role === "owner" ||
    workspace.role === "admin" ||
    workspace.role === "member";
  const canDelete = workspace.role === "owner" || workspace.role === "admin";

  return (
    <>
      <div className="mt-2 flex items-end justify-between gap-4">
        <p className="max-w-xl text-ink-2">
          {projects.length === 0
            ? "Create a project and point it at a bot endpoint."
            : `${projects.length} project${projects.length === 1 ? "" : "s"} in ${workspace.name}.`}
        </p>
        {canWrite ? <NewProjectModal /> : null}
      </div>

      <ProjectsTable projects={projects} canWrite={canWrite} canDelete={canDelete} />
    </>
  );
}

function DashboardSkeleton() {
  return <p className="mt-2 max-w-xl text-ink-2">Loading your workspace…</p>;
}

import { Suspense } from "react";
import { apiGet, type Me, type ProjectList } from "@/lib/api";
import { WorkspaceSetup } from "./workspace-setup";
import { ProjectsTable } from "./projects-table";
import { CreateProjectForm } from "./create-project-form";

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
  const me = await apiGet<Me>("/v1/me");

  if (!me.ok) {
    return (
      <>
        <p className="mt-2 max-w-xl text-ink-2">
          Couldn’t reach the API to load your workspace.
        </p>
        <StatusCard
          title="Connection"
          tone="fail"
          rows={[
            ["API", me.status ? `error ${me.status}` : "unreachable"],
            ["Detail", me.error],
          ]}
        />
      </>
    );
  }

  const { user, workspace } = me.data;

  if (!workspace) {
    return (
      <>
        <p className="mt-2 max-w-xl text-ink-2">
          Choose a workspace before creating projects.
        </p>
        <WorkspaceSetup />
        <StatusCard
          title="Connection"
          tone="pass"
          rows={[
            ["API", "connected"],
            ["User", user.email ?? user.id],
            ["Workspace", "none selected"],
          ]}
        />
      </>
    );
  }

  const list = await apiGet<ProjectList>("/v1/projects");
  if (!list.ok) {
    return (
      <>
        <p className="mt-2 max-w-xl text-ink-2">
          Connected to {workspace.name}, but projects could not be loaded.
        </p>
        <StatusCard
          title="Connection"
          tone="fail"
          rows={[
            ["API", list.status ? `error ${list.status}` : "unreachable"],
            ["Detail", list.error],
            ["Workspace", `${workspace.name} (${workspace.role})`],
          ]}
        />
      </>
    );
  }

  const projects = list.data.projects;

  return (
    <>
      <p className="mt-2 max-w-xl text-ink-2">
        {projects.length === 0
          ? "Create a project and point it at a bot endpoint."
          : `${projects.length} project${projects.length === 1 ? "" : "s"} in ${workspace.name}.`}
      </p>

      <ProjectsTable projects={projects} />
      <CreateProjectForm />

      <StatusCard
        title="Connection"
        tone="pass"
        rows={[
          ["API", "connected"],
          ["User", user.email ?? user.id],
          ["Workspace", `${workspace.name} (${workspace.role})`],
        ]}
      />
    </>
  );
}

function DashboardSkeleton() {
  return (
    <>
      <p className="mt-2 max-w-xl text-ink-2">Loading your workspace…</p>
      <StatusCard title="Connection" rows={[["API", "checking…"]]} />
    </>
  );
}

function StatusCard({
  title,
  rows,
  tone,
}: {
  title: string;
  rows: [string, string][];
  tone?: "pass" | "fail";
}) {
  return (
    <section className="mt-10 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline">
      <div className="flex items-center gap-2">
        <h2 className="text-[15px] font-medium text-ink">{title}</h2>
        {tone ? (
          <span
            className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${
              tone === "pass" ? "text-pass" : "text-fail"
            }`}
          >
            {tone === "pass" ? "Connected" : "Failed"}
          </span>
        ) : null}
      </div>
      <dl className="mt-4 space-y-2.5 text-sm">
        {rows.map(([k, v]) => (
          <div key={k} className="grid grid-cols-[100px_1fr] gap-3">
            <dt className="text-ink-3">{k}</dt>
            <dd className="break-all text-ink-2 tabular-nums">{v}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

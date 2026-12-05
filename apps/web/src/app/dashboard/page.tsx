import { Suspense } from "react";
import { apiGet, type Me } from "@/lib/api";
import { WorkspaceSetup } from "./workspace-setup";

export default function DashboardPage() {
  return (
    <>
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">Dashboard</p>
      <h1 className="mt-2 font-display text-3xl font-semibold tracking-tight">Projects</h1>

      <Suspense fallback={<DashboardSkeleton />}>
        <DashboardBody />
      </Suspense>
    </>
  );
}

async function DashboardBody() {
  const res = await apiGet<Me>("/v1/me");

  if (!res.ok) {
    return (
      <>
        <p className="mt-2 max-w-xl text-ink-2">
          Couldn’t reach the API to load your workspace.
        </p>
        <StatusCard
          title="Connection"
          tone="fail"
          rows={[
            ["API", res.status ? `error ${res.status}` : "unreachable"],
            ["Detail", res.error],
          ]}
        />
      </>
    );
  }

  const { user, workspace } = res.data;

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

  return (
    <>
      <p className="mt-2 max-w-xl text-ink-2">
        No projects yet. Creating one and pointing it at a bot comes next.
      </p>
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
  const dot = tone === "pass" ? "bg-pass" : tone === "fail" ? "bg-fail" : "bg-ink-3";
  return (
    <section className="mt-10 max-w-xl rounded-card border border-line bg-card shadow-hairline">
      <div className="flex items-center gap-2 border-b border-line px-4 py-2.5 text-sm font-medium">
        <span className={`size-1.5 rounded-full ${dot}`} />
        {title}
      </div>
      <dl className="divide-y divide-line text-sm">
        {rows.map(([k, v]) => (
          <div key={k} className="grid grid-cols-[120px_1fr] gap-4 px-4 py-2.5">
            <dt className="text-ink-3">{k}</dt>
            <dd className="font-mono text-[13px] break-all">{v}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

import { Suspense } from "react";
import { apiGet, type Me } from "@/lib/api";

export default function DashboardPage() {
  return (
    <>
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">Dashboard</p>
      <h1 className="mt-2 font-display text-3xl font-semibold tracking-tight">Projects</h1>
      <p className="mt-2 max-w-xl text-ink-2">
        No projects yet. Creating one and pointing it at a bot comes next.
      </p>

      <Suspense fallback={<StatusCard title="Connection" rows={[["API", "checking…"]]} />}>
        <ApiStatus />
      </Suspense>
    </>
  );
}

// Proves the whole chain: Clerk session → Go API verifies the token →
// identity mirrored in Postgres → response.
async function ApiStatus() {
  const res = await apiGet<Me>("/v1/me");
  if (!res.ok) {
    return (
      <StatusCard
        title="Connection"
        tone="fail"
        rows={[
          ["API", res.status ? `error ${res.status}` : "unreachable"],
          ["Detail", res.error],
        ]}
      />
    );
  }
  const { user, workspace } = res.data;
  return (
    <StatusCard
      title="Connection"
      tone="pass"
      rows={[
        ["API", "connected"],
        ["User", user.email ?? user.id],
        ["Workspace", workspace ? `${workspace.name} (${workspace.role})` : "none selected"],
      ]}
    />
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

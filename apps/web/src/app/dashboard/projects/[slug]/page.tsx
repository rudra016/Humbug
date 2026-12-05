import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { adapterLabel, apiGet, type Project } from "@/lib/api";

type PageProps = { params: Promise<{ slug: string }> };

export default function ProjectPage({ params }: PageProps) {
  return (
    <Suspense fallback={<ProjectSkeleton />}>
      <ProjectBody params={params} />
    </Suspense>
  );
}

async function ProjectBody({ params }: PageProps) {
  const { slug } = await params;
  const res = await apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`);

  if (!res.ok) {
    if (res.status === 404) notFound();
    return (
      <>
        <BackLink />
        <p className="mt-6 text-ink-2">
          Couldn’t load this project{res.status ? ` (${res.status})` : ""}.
        </p>
        <p className="mt-2 font-mono text-sm text-fail">{res.error}</p>
      </>
    );
  }

  const project = res.data;
  const cfg = project.bot_config;

  return (
    <>
      <BackLink />
      <p className="mt-6 font-mono text-xs uppercase tracking-[0.14em] text-ink-3">Project</p>
      <h1 className="mt-2 font-display text-3xl font-semibold tracking-tight">{project.name}</h1>
      <p className="mt-2 font-mono text-sm text-ink-3">{project.slug}</p>

      <section className="mt-10 max-w-xl rounded-card border border-line bg-card shadow-hairline">
        <div className="border-b border-line px-4 py-2.5 text-sm font-medium">Settings</div>
        <dl className="divide-y divide-line text-sm">
          <Row label="Adapter" value={adapterLabel(cfg)} />
          {cfg.type === "http" || cfg.type === "chat_completions" ? (
            <Row label="Endpoint" value={String(cfg.url ?? "—")} mono />
          ) : null}
          {cfg.type === "command" ? (
            <Row label="Command" value={String(cfg.command ?? "—")} mono />
          ) : null}
          <Row label="Created" value={formatDate(project.created_at)} mono />
          <Row label="Updated" value={formatDate(project.updated_at)} mono />
        </dl>
      </section>

      <p className="mt-4 text-sm text-ink-3">Read-only for now. Editing comes later.</p>
    </>
  );
}

function BackLink() {
  return (
    <Link href="/dashboard" className="text-sm text-ink-2 underline-offset-2 hover:underline">
      ← Projects
    </Link>
  );
}

function ProjectSkeleton() {
  return (
    <>
      <BackLink />
      <p className="mt-6 text-ink-2">Loading project…</p>
    </>
  );
}

function Row({
  label,
  value,
  mono,
}: {
  label: string;
  value: string;
  mono?: boolean;
}) {
  return (
    <div className="grid grid-cols-[120px_1fr] gap-4 px-4 py-2.5">
      <dt className="text-ink-3">{label}</dt>
      <dd className={mono ? "font-mono text-[13px] break-all" : "break-all"}>{value}</dd>
    </div>
  );
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

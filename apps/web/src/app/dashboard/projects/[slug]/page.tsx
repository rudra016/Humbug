import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import {
  adapterLabel,
  apiGet,
  type Me,
  type Project,
  type ProviderId,
  type ProviderKeyList,
} from "@/lib/api";
import { normalizePersona, type PersonaList } from "@/lib/persona-types";
import type { RoundList } from "@/lib/round-types";
import { PersonasSection } from "./personas-section";
import { RoundsSection } from "./rounds-section";
import { TestConnection } from "./test-connection";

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
  const [projectRes, meRes, personasRes, roundsRes, keysRes] = await Promise.all([
    apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`),
    apiGet<Me>("/v1/me"),
    apiGet<PersonaList>(`/v1/projects/${encodeURIComponent(slug)}/personas`),
    apiGet<RoundList>(`/v1/projects/${encodeURIComponent(slug)}/rounds`),
    apiGet<ProviderKeyList>("/v1/provider-keys"),
  ]);

  if (!projectRes.ok) {
    if (projectRes.status === 404) notFound();
    return (
      <>
        <BackLink />
        <p className="mt-6 text-ink-2">
          Couldn’t load this project{projectRes.status ? ` (${projectRes.status})` : ""}.
        </p>
        <p className="mt-2 text-sm text-fail">{projectRes.error}</p>
      </>
    );
  }

  const project = projectRes.data;
  const cfg = project.bot_config;
  const role = meRes.ok ? meRes.data.workspace?.role : undefined;
  const canWrite = role === "owner" || role === "admin" || role === "member";
  const personas = personasRes.ok
    ? personasRes.data.personas.map(normalizePersona)
    : [];
  const personasError = personasRes.ok
    ? undefined
    : personasRes.error || "Couldn’t load personas.";
  const rounds = roundsRes.ok ? roundsRes.data.rounds : [];
  const roundsError = roundsRes.ok
    ? undefined
    : roundsRes.error || "Couldn’t load rounds.";
  const families = (keysRes.ok ? keysRes.data.keys : [])
    .map((k) => k.provider)
    .filter((p): p is ProviderId => p === "anthropic" || p === "openai" || p === "gemini");

  return (
    <>
      <BackLink />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">{project.name}</h1>
      <p className="mt-2 text-sm text-ink-2">
        <span className="font-mono text-ink-3">{project.slug}</span>
        <span className="text-ink-3"> · </span>
        Settings
      </p>

      <section className="mt-10 max-w-xl rounded-card border border-line bg-card p-5 shadow-hairline">
        <h2 className="text-[15px] font-medium text-ink">Bot</h2>
        <dl className="mt-4 space-y-2.5 text-sm">
          <Row label="Adapter" value={adapterLabel(cfg)} />
          {cfg.type === "http" || cfg.type === "chat_completions" ? (
            <Row label="Endpoint" value={String(cfg.url ?? "—")} mono />
          ) : null}
          {cfg.type === "command" ? (
            <Row label="Command" value={String(cfg.command ?? "—")} mono />
          ) : null}
          <Row label="Created" value={formatDate(project.created_at)} />
          <Row label="Updated" value={formatDate(project.updated_at)} />
        </dl>
      </section>

      <TestConnection slug={project.slug} canWrite={canWrite} />

      <PersonasSection
        slug={project.slug}
        initial={personas}
        canWrite={canWrite}
        loadError={personasError}
      />

      <RoundsSection
        slug={project.slug}
        initial={rounds}
        canWrite={canWrite}
        families={families}
        loadError={roundsError}
      />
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
    <div className="grid grid-cols-[100px_1fr] gap-3">
      <dt className="text-ink-3">{label}</dt>
      <dd
        className={`break-all ${
          mono ? "font-mono text-[13px] text-ink-2" : "tabular-nums text-ink-2"
        }`}
      >
        {value}
      </dd>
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

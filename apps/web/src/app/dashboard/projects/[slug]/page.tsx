import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Cable, KeyRound } from "lucide-react";
import { BackLink } from "@/components/back-link";
import { ProviderIcon } from "@/components/provider-icon";
import { StatusPill } from "@/components/status-pill";
import {
  adapterLabel,
  apiGet,
  PROVIDERS,
  type Me,
  type ModelsResponse,
  type Project,
  type ProviderKeyList,
} from "@/lib/api";
import type { Analysis } from "@/lib/analysis-types";
import { normalizePersona, type PersonaList } from "@/lib/persona-types";
import type { RoundList } from "@/lib/round-types";
import { DeleteProjectButton, EditProjectButton } from "../../project-actions";
import { ProjectInsights } from "./project-insights";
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
  const [projectRes, meRes, personasRes, roundsRes, keysRes, analysisRes, modelsRes] =
    await Promise.all([
      apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`),
      apiGet<Me>("/v1/me"),
      apiGet<PersonaList>(`/v1/projects/${encodeURIComponent(slug)}/personas`),
      apiGet<RoundList>(`/v1/projects/${encodeURIComponent(slug)}/rounds`),
      apiGet<ProviderKeyList>("/v1/provider-keys"),
      apiGet<Analysis>(`/v1/projects/${encodeURIComponent(slug)}/analysis`),
      apiGet<ModelsResponse>("/v1/models"),
    ]);

  if (!projectRes.ok) {
    if (projectRes.status === 404) notFound();
    return (
      <>
        <ProjectsBack />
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
  const canDelete = role === "owner" || role === "admin";
  const personas = personasRes.ok
    ? personasRes.data.personas.map(normalizePersona)
    : [];
  const personasError = personasRes.ok
    ? undefined
    : personasRes.error || "Couldn’t load personas.";
  const analysis: Analysis | null = analysisRes.ok
    ? {
        ...analysisRes.data,
        probes: Array.isArray(analysisRes.data.probes) ? analysisRes.data.probes : [],
        profile: analysisRes.data.profile ?? null,
      }
    : null;
  const rounds = roundsRes.ok ? roundsRes.data.rounds : [];
  const roundsError = roundsRes.ok
    ? undefined
    : roundsRes.error || "Couldn’t load rounds.";
  const keys = keysRes.ok ? keysRes.data.keys : [];
  const models = modelsRes.ok ? modelsRes.data : null;
  const modelsError = modelsRes.ok
    ? undefined
    : modelsRes.error || "Couldn’t load models for this plan.";
  const recent = rounds.slice(0, 5);

  return (
    <>
      <ProjectsBack />
      <div className="mt-6 flex items-start justify-between gap-4">
        <div className="min-w-0">
          <h1 className="font-display text-3xl font-semibold tracking-tight">
            {project.name}
          </h1>
          <p className="mt-2 text-sm text-ink-2">
            <span className="font-mono text-ink-3">{project.slug}</span>
          </p>
        </div>
        {canWrite || canDelete ? (
          <div className="flex shrink-0 items-center gap-1">
            {canWrite ? <EditProjectButton project={project} variant="text" /> : null}
            {canDelete ? <DeleteProjectButton project={project} variant="text" /> : null}
          </div>
        ) : null}
      </div>

      <div className="mt-10 grid gap-10 lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start">
        <div className="min-w-0 space-y-2">
          <ProjectInsights
            slug={project.slug}
            initialAnalysis={analysis}
            initialPersonas={personas}
            canWrite={canWrite}
            personasLoadError={personasError}
          />
          <div className="mt-10">
            <RoundsSection
              slug={project.slug}
              initial={rounds}
              canWrite={canWrite}
              models={models}
              modelsError={modelsError}
              loadError={roundsError}
            />
          </div>
        </div>

        <aside className="space-y-6 lg:sticky lg:top-6">
          <section className="rounded-card border border-line bg-card p-5 shadow-hairline">
            <h2 className="inline-flex items-center gap-2 text-[15px] font-medium text-ink">
              <Cable className="size-4 text-ink-2" aria-hidden />
              Bot
            </h2>
            <dl className="mt-4 space-y-2.5 text-sm">
              <Row label="Adapter" value={adapterLabel(cfg)} />
              {cfg.type === "http" || cfg.type === "chat_completions" ? (
                <Row label="Endpoint" value={String(cfg.url ?? "Not set")} mono />
              ) : null}
              {cfg.type === "command" ? (
                <Row label="Command" value={String(cfg.command ?? "Not set")} mono />
              ) : null}
              <Row label="Updated" value={formatDate(project.updated_at)} />
            </dl>
            <div className="mt-4">
              <TestConnection slug={project.slug} canWrite={canWrite} compact />
            </div>
          </section>

          <section className="rounded-card border border-line bg-card p-5 shadow-hairline">
            <h2 className="inline-flex items-center gap-2 text-[15px] font-medium text-ink">
              <KeyRound className="size-4 text-ink-2" aria-hidden />
              Provider keys
            </h2>
            <p className="mt-2 text-[13px] text-ink-2">
              Caller and validator need two different providers.
            </p>
            <ul className="mt-3 space-y-2">
              {PROVIDERS.map(({ id, label }) => {
                const stored = keys.find((k) => k.provider === id);
                return (
                  <li key={id} className="flex items-center gap-2 text-sm">
                    <ProviderIcon provider={id} />
                    <span className="text-ink">{label}</span>
                    {stored ? (
                      <span className="ml-auto font-mono text-[12px] text-ink-2">
                        ••••{stored.last4}
                      </span>
                    ) : (
                      <span className="ml-auto text-[12px] text-ink-3">Not set</span>
                    )}
                  </li>
                );
              })}
            </ul>
            <Link
              href="/dashboard/settings"
              className="mt-3 inline-block text-[13px] text-ink-2 underline-offset-2 hover:underline"
            >
              Manage in Settings
            </Link>
          </section>

          {recent.length > 0 ? (
            <section className="rounded-card border border-line bg-card p-5 shadow-hairline">
              <h2 className="text-[15px] font-medium text-ink">Recent rounds</h2>
              <ul className="mt-3 space-y-2.5">
                {recent.map((r) => (
                  <li key={r.id}>
                    <Link
                      href={`/dashboard/projects/${encodeURIComponent(project.slug)}/rounds/${encodeURIComponent(r.id)}`}
                      className="block text-sm hover:opacity-80"
                    >
                      <span className="font-medium text-ink">{r.label || "Round"}</span>
                      <span className="ml-2 inline-flex align-middle">
                        <StatusPill status={r.status} />
                      </span>
                      <p className="mt-0.5 text-[12px] tabular-nums text-ink-3">
                        {r.counts.done}/{r.total}
                      </p>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}
        </aside>
      </div>
    </>
  );
}

function ProjectsBack() {
  return <BackLink href="/dashboard" label="Projects" />;
}

function ProjectSkeleton() {
  return (
    <>
      <ProjectsBack />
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
    <div className="grid grid-cols-[5.5rem_1fr] gap-2">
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

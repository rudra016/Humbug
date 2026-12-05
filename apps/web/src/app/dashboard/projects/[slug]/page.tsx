import { Suspense } from "react";
import { notFound } from "next/navigation";
import { BackLink } from "@/components/back-link";
import {
  adapterLabel,
  apiGet,
  type Me,
  type ModelsResponse,
  type Project,
} from "@/lib/api";
import { isActiveAnalysis, type Analysis } from "@/lib/analysis-types";
import { normalizePersona, type PersonaList } from "@/lib/persona-types";
import type { RoundList } from "@/lib/round-types";
import { DeleteProjectButton, EditProjectButton } from "../../project-actions";
import { ProjectInsights } from "./project-insights";
import { Panel, ProjectShell } from "./project-shell";
import { RoundsSection } from "./rounds-section";
import {
  analysisHint,
  isSectionId,
  personasHint,
  roundsHint,
  type SectionId,
} from "./section-hints";
import { TestConnection } from "./test-connection";

type PageProps = {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ section?: string | string[] }>;
};

export default function ProjectPage({ params, searchParams }: PageProps) {
  return (
    <Suspense fallback={<ProjectSkeleton />}>
      <ProjectBody params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function ProjectBody({ params, searchParams }: PageProps) {
  const [{ slug }, query] = await Promise.all([params, searchParams]);
  const section: SectionId = isSectionId(query.section) ? query.section : "rounds";
  const [projectRes, meRes, personasRes, roundsRes, analysisRes, modelsRes] =
    await Promise.all([
      apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`),
      apiGet<Me>("/v1/me"),
      apiGet<PersonaList>(`/v1/projects/${encodeURIComponent(slug)}/personas`),
      apiGet<RoundList>(`/v1/projects/${encodeURIComponent(slug)}/rounds`),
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
  const models = modelsRes.ok ? modelsRes.data : null;
  const modelsError = modelsRes.ok
    ? undefined
    : modelsRes.error || "Couldn’t load models for this plan.";
  const botTarget = cfg.type === "command" ? cfg.command : cfg.url;
  const hints = {
    rounds: roundsHint(rounds.length),
    bot: botTarget ? { text: adapterLabel(cfg) } : { text: "Not set", warn: true },
    analysis: analysisHint(analysis?.status),
    personas: personasHint(
      personas.length,
      isActiveAnalysis(analysis?.status) && personas.length === 0,
    ),
  };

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

      <ProjectShell initialSection={section} initialHints={hints}>
        <Panel id="rounds">
          <RoundsSection
            slug={project.slug}
            initial={rounds}
            canWrite={canWrite}
            models={models}
            modelsError={modelsError}
            loadError={roundsError}
          />
        </Panel>

        <Panel id="bot">
          <section>
            <h2 className="font-display text-xl font-semibold tracking-tight">Bot</h2>
            <p className="mt-2 text-sm text-ink-2">
              Where Humbug sends each message. Change it with Edit above.
            </p>
            <dl className="mt-5 max-w-2xl space-y-2.5 text-sm">
              <Row label="Adapter" value={adapterLabel(cfg)} />
              {cfg.type === "http" || cfg.type === "chat_completions" ? (
                <Row label="Endpoint" value={String(cfg.url ?? "Not set")} mono />
              ) : null}
              {cfg.type === "command" ? (
                <Row label="Command" value={String(cfg.command ?? "Not set")} mono />
              ) : null}
              <Row label="Updated" value={formatDate(project.updated_at)} />
            </dl>
            <div className="mt-6 max-w-2xl">
              <TestConnection slug={project.slug} canWrite={canWrite} />
            </div>
          </section>
        </Panel>

        <ProjectInsights
          slug={project.slug}
          initialAnalysis={analysis}
          initialPersonas={personas}
          canWrite={canWrite}
          personasLoadError={personasError}
        />
      </ProjectShell>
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

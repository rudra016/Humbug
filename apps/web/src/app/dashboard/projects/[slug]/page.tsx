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
import type { IssueList } from "@/lib/issue-types";
import { normalizePersona, type PersonaList } from "@/lib/persona-types";
import type { RoundList } from "@/lib/round-types";
import type { TokenList } from "@/lib/token-types";
import { DeleteProjectButton, EditProjectButton } from "../../project-actions";
import { AgentSection } from "./agent-section";
import { BotSection, type BotRow } from "./bot-section";
import { IssuesSection } from "./issues-section";
import { ProjectInsights } from "./project-insights";
import { Panel, ProjectShell } from "./project-shell";
import { RoundsSection } from "./rounds-section";
import {
  firstUnfinished,
  isSectionId,
  issuesProgress,
  type Progress,
} from "./section-hints";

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
  const [
    projectRes,
    meRes,
    personasRes,
    roundsRes,
    analysisRes,
    modelsRes,
    issuesRes,
    tokensResAll,
    secretsRes,
  ] = await Promise.all([
    apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`),
    apiGet<Me>("/v1/me"),
    apiGet<PersonaList>(`/v1/projects/${encodeURIComponent(slug)}/personas`),
    apiGet<RoundList>(`/v1/projects/${encodeURIComponent(slug)}/rounds`),
    apiGet<Analysis>(`/v1/projects/${encodeURIComponent(slug)}/analysis`),
    apiGet<ModelsResponse>("/v1/models"),
    apiGet<IssueList>(`/v1/projects/${encodeURIComponent(slug)}/issues`),
    // Fetched with the rest, in one round trip; used only by owners and
    // admins (the API refuses anyone else).
    apiGet<TokenList>(`/v1/projects/${encodeURIComponent(slug)}/tokens`),
    apiGet<{
      secrets: { name: string }[];
      used: string[];
      missing: string[];
    }>(`/v1/projects/${encodeURIComponent(slug)}/bot-secrets`),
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
  const canManageTokens = canDelete;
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
  const issues = issuesRes.ok ? (issuesRes.data.issues ?? []) : [];
  const issuesError = issuesRes.ok
    ? undefined
    : issuesRes.error || "Couldn’t load issues.";

  const tokensRes = canManageTokens ? tokensResAll : null;
  const tokens = tokensRes?.ok ? (tokensRes.data.tokens ?? []) : [];
  const agentCap = tokensRes?.ok ? tokensRes.data.cap : null;
  const tokensError =
    canManageTokens && tokensRes && !tokensRes.ok
      ? tokensRes.error || "Couldn’t load API tokens."
      : undefined;

  const setSecrets = secretsRes.ok
    ? (secretsRes.data.secrets ?? []).map((s) => s.name)
    : [];

  const botTarget = cfg.type === "command" ? cfg.command : cfg.url;
  const progress: Progress = {
    target: Boolean(botTarget),
    adapter: adapterLabel(cfg),
    connected: false,
    analysis: analysis?.status ?? null,
    personas: personas.filter((p) => p.enabled).length,
    generating: isActiveAnalysis(analysis?.status) && personas.length === 0,
    rounds: rounds.length,
    ...issuesProgress(issues),
  };
  // A link to a section wins; otherwise open on the first unfinished step.
  const sectionParam = Array.isArray(query.section) ? query.section[0] : query.section;
  const section = isSectionId(sectionParam) ? sectionParam : firstUnfinished(progress);

  const authLabel = botAuthLabel(cfg);
  const botRows: BotRow[] = [
    { label: "Adapter", value: adapterLabel(cfg) },
    cfg.type === "command"
      ? { label: "Command", value: String(cfg.command || "Not set"), mono: Boolean(cfg.command) }
      : { label: "Endpoint", value: String(cfg.url || "Not set"), mono: Boolean(cfg.url) },
    { label: "Auth", value: authLabel },
    { label: "Updated", value: formatDate(project.updated_at) },
  ];
  if (secretsRes.ok && secretsRes.data.missing?.length) {
    botRows.splice(botRows.length - 1, 0, {
      label: "Secrets",
      value: `Missing ${secretsRes.data.missing.join(", ")}`,
    });
  }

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
            {canWrite ? (
              <EditProjectButton
                project={project}
                variant="text"
                setSecrets={setSecrets}
                canManageSecrets={canManageTokens}
              />
            ) : null}
            {canDelete ? <DeleteProjectButton project={project} variant="text" /> : null}
          </div>
        ) : null}
      </div>

      <ProjectShell initialSection={section} initialProgress={progress}>
        <Panel id="bot">
          <BotSection
            slug={project.slug}
            canWrite={canWrite}
            rows={botRows}
            botContext={project.bot_context}
            needsSignIn={authLabel !== "None"}
          />
        </Panel>

        <ProjectInsights
          slug={project.slug}
          initialAnalysis={analysis}
          initialPersonas={personas}
          canWrite={canWrite}
          personasLoadError={personasError}
        />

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

        <Panel id="issues">
          <IssuesSection
            slug={project.slug}
            initial={issues}
            canWrite={canWrite}
            loadError={issuesError}
          />
        </Panel>

        <Panel id="agent">
          <AgentSection
            slug={project.slug}
            canManage={canManageTokens}
            tokens={tokens}
            agentCap={agentCap}
            tokensError={tokensError}
          />
        </Panel>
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

function botAuthLabel(cfg: Project["bot_config"]): string {
  const auth = cfg.auth;
  if (auth && typeof auth === "object" && !Array.isArray(auth) && "login" in (auth as object)) {
    return "Log in first";
  }
  const headers = cfg.headers;
  if (headers && typeof headers === "object" && !Array.isArray(headers)) {
    for (const v of Object.values(headers as Record<string, unknown>)) {
      if (typeof v === "string" && /\$\{[A-Z][A-Z0-9_]{0,63}\}/.test(v)) {
        return "API key or token";
      }
    }
  }
  return "None";
}

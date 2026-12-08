"use server";

import { redirect } from "next/navigation";
import { revalidatePath } from "next/cache";
import { apiDelete, apiGet, apiGetText, apiPatch, apiPost, apiPut, type Project } from "@/lib/api";
import type { Analysis } from "@/lib/analysis-types";
import { parseModelChoice, type CheckResult } from "@/lib/api-types";
import {
  normalizePersona,
  type LibraryPreset,
  type Persona,
  type PersonaLibraryList,
  type PersonaList,
} from "@/lib/persona-types";
import type {
  Compare,
  Issue,
  IssueDetail,
  IssueList,
} from "@/lib/issue-types";
import type { Round, RoundShare, RunSummary } from "@/lib/round-types";
import type {
  AgentCap,
  CreateTokenResponse,
  ProjectToken,
  TokenList,
} from "@/lib/token-types";

export type CheckConnectionState = {
  pending?: boolean;
  /** Transport / auth failure (not a bot CheckResult). */
  error?: string;
  status?: number;
  result?: CheckResult;
  message?: string;
};

export async function checkConnection(
  _prev: CheckConnectionState,
  formData: FormData,
): Promise<CheckConnectionState> {
  const slug = String(formData.get("slug") ?? "").trim();
  const message = String(formData.get("message") ?? "").trim();
  if (!slug) {
    return { error: "Missing project.", message };
  }

  const body = message ? { message } : {};
  const res = await apiPost<CheckResult>(
    `/v1/projects/${encodeURIComponent(slug)}/check`,
    body,
  );

  if (!res.ok) {
    if (res.status === 403) {
      return {
        error: "You need write access to test the connection.",
        status: 403,
        message,
      };
    }
    if (res.status === 404) {
      return { error: "Project not found.", status: 404, message };
    }
    if (res.status === 400) {
      return {
        error: res.error || "Invalid check request.",
        status: 400,
        message,
      };
    }
    return {
      error: res.error || "Could not reach the API.",
      status: res.status,
      message,
    };
  }

  return { result: res.data, message };
}

/** Save a reply path found by Test connection as response.reply. */
export async function setReplyPath(
  slug: string,
  replyPath: string,
): Promise<{ ok: true } | { ok: false; error: string }> {
  const path = replyPath.trim();
  if (!slug || !path) {
    return { ok: false, error: "Missing project or reply path." };
  }

  const current = await apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`);
  if (!current.ok) {
    return { ok: false, error: current.error || "Could not load the project." };
  }

  const existing =
    current.data.bot_config && typeof current.data.bot_config === "object"
      ? ({ ...current.data.bot_config } as Record<string, unknown>)
      : {};
  const prev =
    existing.response &&
    typeof existing.response === "object" &&
    !Array.isArray(existing.response)
      ? { ...(existing.response as Record<string, unknown>) }
      : {};
  prev.reply = path;
  existing.response = prev;

  const res = await apiPatch<Project>(`/v1/projects/${encodeURIComponent(slug)}`, {
    bot_config: existing,
  });
  if (!res.ok) {
    return {
      ok: false,
      error: res.fields?.bot_config || res.error || "Could not save the reply path.",
    };
  }

  revalidatePath(`/dashboard/projects/${slug}`);
  return { ok: true };
}

/** Save a suggested say.body from Test connection, then re-run the check. */
export async function applySuggestedBody(
  slug: string,
  body: unknown,
  message: string,
): Promise<CheckConnectionState> {
  const s = slug.trim();
  if (!s) return { error: "Missing project.", message };

  if (body === null || typeof body !== "object") {
    return { error: "Missing request body suggestion.", message };
  }

  const current = await apiGet<Project>(`/v1/projects/${encodeURIComponent(s)}`);
  if (!current.ok) {
    return {
      error: current.error || "Could not load the project.",
      message,
    };
  }

  const existing =
    current.data.bot_config && typeof current.data.bot_config === "object"
      ? ({ ...current.data.bot_config } as Record<string, unknown>)
      : {};
  const say =
    existing.say && typeof existing.say === "object" && !Array.isArray(existing.say)
      ? { ...(existing.say as Record<string, unknown>) }
      : {};
  say.body = body;
  existing.say = say;

  const patch = await apiPatch<Project>(`/v1/projects/${encodeURIComponent(s)}`, {
    bot_config: existing,
  });
  if (!patch.ok) {
    return {
      error:
        patch.fields?.bot_config ||
        patch.error ||
        "Could not save the request body.",
      message,
    };
  }

  revalidatePath(`/dashboard/projects/${s}`);

  const checkBody = message.trim() ? { message: message.trim() } : {};
  const res = await apiPost<CheckResult>(
    `/v1/projects/${encodeURIComponent(s)}/check`,
    checkBody,
  );
  if (!res.ok) {
    if (res.status === 403) {
      return {
        error: "You need write access to test the connection.",
        status: 403,
        message,
      };
    }
    return {
      error: res.error || "Saved the request body, but the check failed to run.",
      status: res.status,
      message,
    };
  }
  return { result: res.data, message };
}

export type PersonaActionResult =
  | { ok: true; persona: Persona }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export type StarterPersonasResult =
  | { ok: true; personas: Persona[] }
  | { ok: false; error: string; status?: number };

function writeDenied(status: number, error: string): PersonaActionResult {
  if (status === 403) {
    return { ok: false, error: "You need write access to change personas.", status: 403 };
  }
  if (status === 404) {
    return { ok: false, error: "Not found.", status: 404 };
  }
  return { ok: false, error: error || "Could not reach the API.", status };
}

export async function patchPersona(
  slug: string,
  id: string,
  body: {
    enabled?: boolean;
    name?: string;
    brief?: string;
    expected?: string;
    unknown_terms?: string[];
  },
): Promise<PersonaActionResult> {
  const s = slug.trim();
  const personaId = id.trim();
  if (!s || !personaId) {
    return { ok: false, error: "Missing project or persona." };
  }

  const res = await apiPatch<Persona>(
    `/v1/projects/${encodeURIComponent(s)}/personas/${encodeURIComponent(personaId)}`,
    body,
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Invalid persona update.",
        status: 400,
        fields: res.fields,
      };
    }
    return writeDenied(res.status, res.error);
  }
  return { ok: true, persona: normalizePersona(res.data) };
}

export async function addStarterPersonas(slug: string): Promise<StarterPersonasResult> {
  const s = slug.trim();
  if (!s) {
    return { ok: false, error: "Missing project." };
  }

  const res = await apiPost<PersonaList>(
    `/v1/projects/${encodeURIComponent(s)}/personas/starter`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "You need write access to add personas.", status: 403 };
    }
    if (res.status === 404) {
      return { ok: false, error: "Project not found.", status: 404 };
    }
    return { ok: false, error: res.error || "Could not reach the API.", status: res.status };
  }
  return { ok: true, personas: res.data.personas.map(normalizePersona) };
}

export type CreateRoundState = {
  error?: string;
  fields?: Record<string, string>;
  values?: {
    label?: string;
    repeats?: string;
    caller?: string;
    validator?: string;
  };
};

export async function createRound(
  _prev: CreateRoundState,
  formData: FormData,
): Promise<CreateRoundState> {
  const slug = String(formData.get("slug") ?? "").trim();
  const label = String(formData.get("label") ?? "").trim();
  const repeatsRaw = String(formData.get("repeats") ?? "3").trim();
  const callerRaw = String(formData.get("caller") ?? "").trim();
  const validatorRaw = String(formData.get("validator") ?? "").trim();
  const values = {
    label,
    repeats: repeatsRaw,
    caller: callerRaw,
    validator: validatorRaw,
  };

  if (!slug) {
    return { error: "Missing project.", values };
  }

  const caller = parseModelChoice(callerRaw);
  if (!caller) {
    return {
      error: "Pick a caller model.",
      fields: { caller: "Pick a caller model." },
      values,
    };
  }

  const repeats = Number(repeatsRaw);
  const body: Record<string, unknown> = {
    caller: { family: caller.family, model: caller.model },
  };
  if (label) body.label = label;
  if (Number.isFinite(repeats)) body.repeats = repeats;

  if (validatorRaw) {
    const validator = parseModelChoice(validatorRaw);
    if (!validator) {
      return {
        error: "Pick a validator model.",
        fields: { validator: "Pick a validator model." },
        values,
      };
    }
    body.validator = { family: validator.family, model: validator.model };
  }

  const res = await apiPost<Round>(
    `/v1/projects/${encodeURIComponent(slug)}/rounds`,
    body,
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        error: res.error || "Could not start round.",
        fields: res.fields,
        values,
      };
    }
    if (res.status === 403) {
      return { error: "You need write access to start a round.", values };
    }
    return { error: res.error || "Could not start round.", values };
  }
  // Server redirect (no client push) so Back from the round returns to the project
  // without re-firing a stale roundId effect.
  redirect(
    `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(res.data.id)}`,
  );
}

export type RoundActionResult =
  | { ok: true; round: Round }
  | { ok: false; error: string; status?: number };

export type ShareRoundResult =
  | { ok: true; share: RoundShare; created: boolean }
  | { ok: false; error: string; status?: number };

export async function shareRound(
  slug: string,
  roundId: string,
): Promise<ShareRoundResult> {
  const res = await apiPost<RoundShare>(
    `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}/share`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "You need write access to share a round.", status: 403 };
    }
    if (res.status === 404) {
      return { ok: false, error: "Round not found.", status: 404 };
    }
    return { ok: false, error: res.error || "Could not share this round.", status: res.status };
  }
  revalidatePath(
    `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}`,
  );
  return { ok: true, share: res.data, created: res.status === 201 };
}

export async function unshareRound(
  slug: string,
  roundId: string,
): Promise<{ ok: true } | { ok: false; error: string; status?: number }> {
  const res = await apiDelete(
    `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}/share`,
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "You need write access to stop sharing.", status: 403 };
    }
    if (res.status === 404) {
      return { ok: false, error: "Round not found.", status: 404 };
    }
    return { ok: false, error: res.error || "Could not stop sharing.", status: res.status };
  }
  revalidatePath(
    `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}`,
  );
  return { ok: true };
}

export type RetryRunResult =
  | { ok: true; run: RunSummary }
  | { ok: false; error: string; status?: number };

export async function cancelRound(slug: string, roundId: string): Promise<RoundActionResult> {
  const res = await apiPost<Round>(
    `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}/cancel`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "You need write access to cancel a round.", status: 403 };
    }
    return { ok: false, error: res.error || "Could not cancel round.", status: res.status };
  }
  return { ok: true, round: res.data };
}

export async function rescoreRound(slug: string, roundId: string): Promise<RoundActionResult> {
  const res = await apiPost<Round>(
    `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}/rescore`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "Only owners and admins can rescore.", status: 403 };
    }
    if (res.status === 409) {
      return { ok: false, error: res.error || "Only done rounds can be rescored.", status: 409 };
    }
    return { ok: false, error: res.error || "Could not rescore.", status: res.status };
  }
  return { ok: true, round: res.data };
}

export type RecheckResult =
  | { ok: true; round: Round }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

/** Starts a recheck of a done round (POST …/rounds/{id}/recheck). */
export async function startRecheck(
  slug: string,
  roundId: string,
  opts?: { label?: string; persona_ids?: string[]; repeats?: number },
): Promise<RecheckResult> {
  const s = slug.trim();
  const rid = roundId.trim();
  if (!s || !rid) return { ok: false, error: "Missing project or round." };
  const body: { label?: string; persona_ids?: string[]; repeats?: number } = {};
  if (opts?.label?.trim()) body.label = opts.label.trim();
  if (opts?.persona_ids?.length) body.persona_ids = opts.persona_ids;
  if (
    opts?.repeats != null &&
    Number.isFinite(opts.repeats) &&
    opts.repeats >= 1 &&
    opts.repeats <= 10
  ) {
    body.repeats = Math.trunc(opts.repeats);
  }
  const res = await apiPost<Round>(
    `/v1/projects/${encodeURIComponent(s)}/rounds/${encodeURIComponent(rid)}/recheck`,
    body,
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not start the recheck.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        error: "You need write access to start a recheck.",
        status: 403,
      };
    }
    if (res.status === 409) {
      return {
        ok: false,
        error: res.error || "Only a done round can be rechecked.",
        status: 409,
      };
    }
    if (res.status === 404) {
      return { ok: false, error: "Round not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not start the recheck.",
      status: res.status,
    };
  }
  return { ok: true, round: res.data };
}

export type CompareResult =
  | { ok: true; compare: Compare }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function getCompare(
  slug: string,
  roundId: string,
  withRoundId?: string,
): Promise<CompareResult> {
  const s = slug.trim();
  const rid = roundId.trim();
  if (!s || !rid) return { ok: false, error: "Missing project or round." };
  const q =
    withRoundId && withRoundId.trim()
      ? `?with=${encodeURIComponent(withRoundId.trim())}`
      : "";
  const res = await apiGet<Compare>(
    `/v1/projects/${encodeURIComponent(s)}/rounds/${encodeURIComponent(rid)}/compare${q}`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not load the comparison.",
      status: res.status,
      fields: res.fields,
    };
  }
  return { ok: true, compare: res.data };
}

export async function retryRun(slug: string, runId: string): Promise<RetryRunResult> {
  const res = await apiPost<RunSummary>(
    `/v1/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(runId)}/retry`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "You need write access to retry a run.", status: 403 };
    }
    if (res.status === 409) {
      return { ok: false, error: res.error || "This run can’t be retried.", status: 409 };
    }
    return { ok: false, error: res.error || "Could not retry run.", status: res.status };
  }
  return { ok: true, run: res.data };
}

export type AnalysisResult =
  | { ok: true; analysis: Analysis }
  | { ok: false; status: number; error: string; fields?: Record<string, string> };

function normalizeAnalysis(raw: Analysis): Analysis {
  return {
    ...raw,
    probes: Array.isArray(raw.probes) ? raw.probes : [],
    profile: raw.profile ?? null,
    model:
      raw.model && typeof raw.model === "object"
        ? raw.model
        : { family: "unknown", model: "" },
  };
}

export async function getProjectAnalysis(slug: string): Promise<AnalysisResult> {
  const s = slug.trim();
  if (!s) return { ok: false, status: 0, error: "Missing project." };

  const res = await apiGet<Analysis>(`/v1/projects/${encodeURIComponent(s)}/analysis`);
  if (!res.ok) {
    return {
      ok: false,
      status: res.status,
      error: res.error || "Could not load analysis.",
    };
  }
  return { ok: true, analysis: normalizeAnalysis(res.data) };
}

export async function startProjectAnalysis(slug: string): Promise<AnalysisResult> {
  const s = slug.trim();
  if (!s) return { ok: false, status: 0, error: "Missing project." };

  const res = await apiPost<Analysis>(`/v1/projects/${encodeURIComponent(s)}/analyze`, {});
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        status: 400,
        error: res.error || "Could not start analysis.",
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        status: 403,
        error: "You need write access to analyze the bot.",
      };
    }
    if (res.status === 409) {
      return {
        ok: false,
        status: 409,
        error: res.error || "An analysis is already running.",
      };
    }
    return {
      ok: false,
      status: res.status,
      error: res.error || "Could not start analysis.",
    };
  }
  return { ok: true, analysis: normalizeAnalysis(res.data) };
}

export async function listProjectPersonas(slug: string): Promise<StarterPersonasResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };

  const res = await apiGet<PersonaList>(`/v1/projects/${encodeURIComponent(s)}/personas`);
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Couldn’t load personas.",
      status: res.status,
    };
  }
  return { ok: true, personas: res.data.personas.map(normalizePersona) };
}

export type LibraryListResult =
  | { ok: true; presets: LibraryPreset[] }
  | { ok: false; error: string; status?: number };

export async function listPersonaLibrary(): Promise<LibraryListResult> {
  const res = await apiGet<PersonaLibraryList>("/v1/persona-library");
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Couldn’t load the persona library.",
      status: res.status,
    };
  }
  const presets = Array.isArray(res.data.presets) ? res.data.presets : [];
  return { ok: true, presets };
}

export type QueuePersonasResult =
  | { ok: true; queued: true }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function addLibraryPersonas(
  slug: string,
  faces: number[],
): Promise<QueuePersonasResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  if (faces.length === 0) {
    return { ok: false, error: "Choose at least one preset.", fields: { faces: "choose at least one preset" } };
  }

  const res = await apiPost<{ queued: boolean; faces: number[] }>(
    `/v1/projects/${encodeURIComponent(s)}/personas/library`,
    { faces },
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not add presets.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return { ok: false, error: "You need write access to add personas.", status: 403 };
    }
    return { ok: false, error: res.error || "Could not add presets.", status: res.status };
  }
  return { ok: true, queued: true };
}

/** Max bytes for bot_context — matches apps/api maxBotContext (200 KiB). */
const maxBotContextBytes = 200 << 10;

export type BotContextResult =
  | { ok: true; bot_context: string | null }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

/** Saves or clears the optional system prompt (PATCH bot_context). "" clears. */
export async function updateBotContext(
  slug: string,
  botContext: string,
): Promise<BotContextResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  if (new TextEncoder().encode(botContext).length > maxBotContextBytes) {
    return {
      ok: false,
      error: "System prompt is too large (max 200 KB).",
      status: 400,
      fields: { bot_context: "too large" },
    };
  }

  const res = await apiPatch<{ bot_context: string | null }>(
    `/v1/projects/${encodeURIComponent(s)}`,
    { bot_context: botContext },
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not save the system prompt.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        error: "You need write access to edit the system prompt.",
        status: 403,
      };
    }
    if (res.status === 404) {
      return { ok: false, error: "Project not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not save the system prompt.",
      status: res.status,
    };
  }
  return { ok: true, bot_context: res.data.bot_context };
}

export async function rewriteLibraryPersonas(slug: string): Promise<QueuePersonasResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };

  const res = await apiPost<{ queued: boolean; rewrite: boolean }>(
    `/v1/projects/${encodeURIComponent(s)}/personas/rewrite`,
    {},
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not rewrite personas.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return { ok: false, error: "You need write access to rewrite personas.", status: 403 };
    }
    return { ok: false, error: res.error || "Could not rewrite personas.", status: res.status };
  }
  return { ok: true, queued: true };
}

export type ListIssuesResult =
  | { ok: true; issues: Issue[] }
  | { ok: false; error: string; status?: number };

export async function listIssues(slug: string): Promise<ListIssuesResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiGet<IssueList>(
    `/v1/projects/${encodeURIComponent(s)}/issues`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not load issues.",
      status: res.status,
    };
  }
  return { ok: true, issues: res.data.issues ?? [] };
}

export type IssueDetailResult =
  | { ok: true; issue: Issue; evidence: IssueDetail["evidence"] }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function getIssue(
  slug: string,
  id: string,
): Promise<IssueDetailResult> {
  const s = slug.trim();
  const issueId = id.trim();
  if (!s || !issueId) return { ok: false, error: "Missing project or issue." };
  const res = await apiGet<IssueDetail>(
    `/v1/projects/${encodeURIComponent(s)}/issues/${encodeURIComponent(issueId)}`,
  );
  if (!res.ok) {
    if (res.status === 404) {
      return { ok: false, error: "Issue not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not load the issue.",
      status: res.status,
    };
  }
  return {
    ok: true,
    issue: res.data.issue,
    evidence: res.data.evidence ?? [],
  };
}

export async function dismissIssue(
  slug: string,
  id: string,
  reason: string,
): Promise<IssueDetailResult> {
  const s = slug.trim();
  const issueId = id.trim();
  if (!s || !issueId) return { ok: false, error: "Missing project or issue." };
  const res = await apiPost<IssueDetail>(
    `/v1/projects/${encodeURIComponent(s)}/issues/${encodeURIComponent(issueId)}/dismiss`,
    { reason },
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not dismiss the issue.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        error: "You need write access to dismiss issues.",
        status: 403,
      };
    }
    if (res.status === 404) {
      return { ok: false, error: "Issue not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not dismiss the issue.",
      status: res.status,
    };
  }
  return {
    ok: true,
    issue: res.data.issue,
    evidence: res.data.evidence ?? [],
  };
}

export async function reopenIssue(
  slug: string,
  id: string,
): Promise<IssueDetailResult> {
  const s = slug.trim();
  const issueId = id.trim();
  if (!s || !issueId) return { ok: false, error: "Missing project or issue." };
  const res = await apiPost<IssueDetail>(
    `/v1/projects/${encodeURIComponent(s)}/issues/${encodeURIComponent(issueId)}/reopen`,
    {},
  );
  if (!res.ok) {
    if (res.status === 403) {
      return {
        ok: false,
        error: "You need write access to reopen issues.",
        status: 403,
      };
    }
    if (res.status === 404) {
      return { ok: false, error: "Issue not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not reopen the issue.",
      status: res.status,
    };
  }
  return {
    ok: true,
    issue: res.data.issue,
    evidence: res.data.evidence ?? [],
  };
}

export async function listRoundIssues(
  slug: string,
  roundId: string,
): Promise<ListIssuesResult> {
  const s = slug.trim();
  const rid = roundId.trim();
  if (!s || !rid) return { ok: false, error: "Missing project or round." };
  const res = await apiGet<IssueList>(
    `/v1/projects/${encodeURIComponent(s)}/rounds/${encodeURIComponent(rid)}/issues`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not load the round’s issues.",
      status: res.status,
    };
  }
  return { ok: true, issues: res.data.issues ?? [] };
}

export type FixBriefResult =
  | { ok: true; markdown: string }
  | { ok: false; error: string; status?: number };

/** Markdown fix brief for a coding agent. Omit roundId for the whole project. */
export async function fetchFixBrief(
  slug: string,
  roundId?: string,
): Promise<FixBriefResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const q =
    roundId && roundId.trim()
      ? `?round=${encodeURIComponent(roundId.trim())}`
      : "";
  const res = await apiGetText(
    `/v1/projects/${encodeURIComponent(s)}/brief${q}`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not load the fix brief.",
      status: res.status,
    };
  }
  return { ok: true, markdown: res.data };
}

export type ListTokensResult =
  | { ok: true; tokens: ProjectToken[]; cap: AgentCap }
  | { ok: false; error: string; status?: number };

export async function listProjectTokens(slug: string): Promise<ListTokensResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiGet<TokenList>(
    `/v1/projects/${encodeURIComponent(s)}/tokens`,
  );
  if (!res.ok) {
    if (res.status === 403) {
      return {
        ok: false,
        error: "Only owners and admins can manage API tokens.",
        status: 403,
      };
    }
    return {
      ok: false,
      error: res.error || "Could not load tokens.",
      status: res.status,
    };
  }
  return {
    ok: true,
    tokens: res.data.tokens ?? [],
    cap: res.data.cap,
  };
}

export type CreateTokenResult =
  | { ok: true; token: ProjectToken; secret: string }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function createProjectToken(
  slug: string,
  name: string,
): Promise<CreateTokenResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiPost<CreateTokenResponse>(
    `/v1/projects/${encodeURIComponent(s)}/tokens`,
    { name },
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not create the token.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        error: "Only owners and admins can create API tokens.",
        status: 403,
      };
    }
    return {
      ok: false,
      error: res.error || "Could not create the token.",
      status: res.status,
    };
  }
  return { ok: true, token: res.data.token, secret: res.data.secret };
}

export type RevokeTokenResult =
  | { ok: true }
  | { ok: false; error: string; status?: number };

export async function revokeProjectToken(
  slug: string,
  tokenId: string,
): Promise<RevokeTokenResult> {
  const s = slug.trim();
  const id = tokenId.trim();
  if (!s || !id) return { ok: false, error: "Missing project or token." };
  const res = await apiDelete(
    `/v1/projects/${encodeURIComponent(s)}/tokens/${encodeURIComponent(id)}`,
  );
  if (!res.ok) {
    if (res.status === 403) {
      return {
        ok: false,
        error: "Only owners and admins can revoke API tokens.",
        status: 403,
      };
    }
    if (res.status === 404) {
      return { ok: false, error: "Token not found.", status: 404 };
    }
    return {
      ok: false,
      error: res.error || "Could not revoke the token.",
      status: res.status,
    };
  }
  return { ok: true };
}

export type SetCapResult =
  | { ok: true; cap: AgentCap }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function setAgentCap(
  slug: string,
  dailyUsd: number,
): Promise<SetCapResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiPut<{ cap: AgentCap }>(
    `/v1/projects/${encodeURIComponent(s)}/agent-cap`,
    { daily_usd: dailyUsd },
  );
  if (!res.ok) {
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Could not set the cap.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 403) {
      return {
        ok: false,
        error: "Only owners and admins can set the agent cap.",
        status: 403,
      };
    }
    return {
      ok: false,
      error: res.error || "Could not set the cap.",
      status: res.status,
    };
  }
  return { ok: true, cap: res.data.cap };
}


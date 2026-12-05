"use server";

import { apiPatch, apiPost, type CheckResult } from "@/lib/api";
import { normalizePersona, type Persona, type PersonaList } from "@/lib/persona-types";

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

import "server-only";
import { auth } from "@clerk/nextjs/server";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export type ApiResult<T> =
  | { ok: true; data: T; status: number }
  | { ok: false; status: number; error: string; fields?: Record<string, string> };

/**
 * Calls the Go API from a server component or action, forwarding the signed-in
 * user's Clerk session token. The API verifies it with Clerk's public keys.
 * Signed-out visitors are redirected to sign in.
 */
export async function apiGet<T>(path: string): Promise<ApiResult<T>> {
  return apiFetch<T>(path, { method: "GET" });
}

export async function apiPost<T>(path: string, body: unknown): Promise<ApiResult<T>> {
  return apiFetch<T>(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function apiPatch<T>(path: string, body: unknown): Promise<ApiResult<T>> {
  return apiFetch<T>(path, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function apiPut<T>(path: string, body: unknown): Promise<ApiResult<T>> {
  return apiFetch<T>(path, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export async function apiDelete<T = Record<string, never>>(path: string): Promise<ApiResult<T>> {
  return apiFetch<T>(path, { method: "DELETE" });
}

async function apiFetch<T>(
  path: string,
  init: RequestInit,
): Promise<ApiResult<T>> {
  const { getToken } = await auth.protect();
  const token = await getToken();
  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, {
      ...init,
      headers: {
        ...(init.headers ?? {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
      },
      cache: "no-store",
    });
  } catch {
    return {
      ok: false,
      status: 0,
      error: `Can't reach the API at ${API_URL}. Is it running (make api)?`,
    };
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    return {
      ok: false,
      status: res.status,
      error: typeof body.error === "string" ? body.error : res.statusText,
      fields:
        body.fields && typeof body.fields === "object"
          ? (body.fields as Record<string, string>)
          : undefined,
    };
  }
  return { ok: true, data: body as T, status: res.status };
}

export type Me = {
  user: { id: string; email: string | null; name: string | null; image_url: string | null };
  workspace: { id: string; name: string; slug: string | null; role: string } | null;
};

export type BotConfig = {
  type: "http" | "chat_completions" | "command";
  url?: string;
  command?: string;
  [key: string]: unknown;
};

export type Project = {
  id: string;
  name: string;
  slug: string;
  bot_config: BotConfig;
  bot_context: string | null;
  bot_profile: unknown;
  created_by: string | null;
  created_at: string;
  updated_at: string;
};

export type ProjectList = { projects: Project[] };

/** POST /v1/projects/{slug}/check — from packages/core/bot.CheckResult. */
export type CheckStep = {
  event: "start" | "say" | "end" | string;
  status: number;
  latency_ms: number;
  reply: string;
  ended?: string;
  notes?: string[];
  error?: string;
  raw?: string;
};

export type CheckResult = {
  ok: boolean;
  problem?: string;
  steps: CheckStep[];
};

export function adapterLabel(config: BotConfig | null | undefined): string {
  if (!config?.type) return "unknown";
  if (config.type === "http") return "HTTP";
  if (config.type === "chat_completions") return "Chat completions";
  if (config.type === "command") return "Command";
  return config.type;
}

export type ProviderId = "anthropic" | "openai" | "gemini";

export type ProviderKey = {
  provider: ProviderId | string;
  last4: string;
  created_at: string;
};

export type ProviderKeyList = { keys: ProviderKey[] };

export const PROVIDERS: { id: ProviderId; label: string }[] = [
  { id: "anthropic", label: "Anthropic" },
  { id: "openai", label: "OpenAI" },
  { id: "gemini", label: "Gemini" },
];

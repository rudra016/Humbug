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

export type {
  BotConfig,
  CheckResult,
  CheckStep,
  Me,
  ModelsResponse,
  OfferedModel,
  Project,
  ProjectList,
  ProviderId,
  ProviderKey,
  ProviderKeyList,
  UsageRow,
  UsageSummary,
} from "@/lib/api-types";
export {
  adapterLabel,
  modelChoiceLabel,
  modelChoiceValue,
  parseModelChoice,
  PROVIDERS,
} from "@/lib/api-types";

"use server";

import { apiDelete, apiPost, apiPut } from "@/lib/api";
import type {
  ProviderId,
  ProviderKey,
  ProviderKeyCheck,
} from "@/lib/api-types";

export type KeyActionResult =
  | { ok: true; key?: ProviderKey }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export type CheckKeyResult =
  | { ok: true; models: string[] }
  | { ok: false; error: string; status?: number };

export async function putProviderKey(
  provider: ProviderId,
  key: string,
): Promise<KeyActionResult> {
  const res = await apiPut<ProviderKey>(`/v1/provider-keys/${provider}`, { key });
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "Only owners and admins can manage keys.", status: 403 };
    }
    if (res.status === 400) {
      return {
        ok: false,
        error: res.error || "Invalid key.",
        status: 400,
        fields: res.fields,
      };
    }
    if (res.status === 503) {
      return {
        ok: false,
        error: res.error || "The server can’t store keys right now.",
        status: 503,
      };
    }
    return { ok: false, error: res.error || "Could not save key.", status: res.status };
  }
  return { ok: true, key: res.data };
}

export async function deleteProviderKey(provider: ProviderId): Promise<KeyActionResult> {
  const res = await apiDelete(`/v1/provider-keys/${provider}`);
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "Only owners and admins can manage keys.", status: 403 };
    }
    if (res.status === 404) {
      return { ok: false, error: "No key stored for that provider.", status: 404 };
    }
    return { ok: false, error: res.error || "Could not remove key.", status: res.status };
  }
  return { ok: true };
}

export async function checkProviderKey(provider: ProviderId): Promise<CheckKeyResult> {
  const res = await apiPost<ProviderKeyCheck>(`/v1/provider-keys/${provider}/check`, {});
  if (!res.ok) {
    if (res.status === 403) {
      return { ok: false, error: "Only owners and admins can check keys.", status: 403 };
    }
    if (res.status === 404) {
      return { ok: false, error: "No key stored for that provider.", status: 404 };
    }
    return { ok: false, error: res.error || "Could not check key.", status: res.status };
  }
  // API returns 200 for both pass and fail; body carries ok.
  if (res.data.ok) {
    return { ok: true, models: res.data.models ?? [] };
  }
  return { ok: false, error: res.data.error || "Key check failed.", status: 200 };
}

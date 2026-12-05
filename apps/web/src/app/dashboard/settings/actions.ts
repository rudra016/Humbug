"use server";

import { apiDelete, apiPut } from "@/lib/api";
import type { ProviderId, ProviderKey } from "@/lib/api-types";

export type KeyActionResult =
  | { ok: true; key?: ProviderKey }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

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

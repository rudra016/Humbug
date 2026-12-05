"use server";

import { apiPost, type CheckResult } from "@/lib/api";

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

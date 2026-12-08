/**
 * Unauthenticated calls to the Go API (shared round reports).
 * Do not use for member routes — those go through lib/api.ts.
 */

export type PublicApiResult<T> =
  | { ok: true; data: T; status: number }
  | { ok: false; status: number; error: string };

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function publicApiGet<T>(path: string): Promise<PublicApiResult<T>> {
  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, { method: "GET", cache: "no-store" });
  } catch {
    return {
      ok: false,
      status: 0,
      error: `Can't reach the API at ${API_URL}.`,
    };
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    return {
      ok: false,
      status: res.status,
      error: typeof body.error === "string" ? body.error : res.statusText || "Request failed",
    };
  }
  return { ok: true, data: body as T, status: res.status };
}

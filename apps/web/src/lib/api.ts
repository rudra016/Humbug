import "server-only";
import { auth } from "@clerk/nextjs/server";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export type ApiResult<T> =
  | { ok: true; data: T }
  | { ok: false; status: number; error: string };

/**
 * Calls the Go API from a server component or action, forwarding the signed-in
 * user's Clerk session token. The API verifies it with Clerk's public keys.
 * Signed-out visitors are redirected to sign in.
 */
export async function apiGet<T>(path: string): Promise<ApiResult<T>> {
  const { getToken } = await auth.protect();
  const token = await getToken();
  let res: Response;
  try {
    res = await fetch(`${API_URL}${path}`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      cache: "no-store",
    });
  } catch {
    return { ok: false, status: 0, error: `Can't reach the API at ${API_URL}. Is it running (make api)?` };
  }
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    return { ok: false, status: res.status, error: body.error ?? res.statusText };
  }
  return { ok: true, data: body as T };
}

export type Me = {
  user: { id: string; email: string | null; name: string | null; image_url: string | null };
  workspace: { id: string; name: string; slug: string | null; role: string } | null;
};

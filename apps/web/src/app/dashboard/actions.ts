"use server";

import { redirect } from "next/navigation";
import { revalidatePath } from "next/cache";
import {
  apiDelete,
  apiGet,
  apiPatch,
  apiPost,
  apiPut,
  type Project,
} from "@/lib/api";
import {
  authDraftFromConfig,
  buildAuthPatch,
  mergeBotConfig,
  type AuthDraft,
  type AuthMode,
  type LoginFieldDraft,
} from "@/lib/bot-auth";
import {
  applyResponseDraft,
  type PathLabelRow,
  type ResponseDraft,
} from "@/lib/bot-response";
import {
  applyRequestDraft,
  type RequestDraft,
} from "@/lib/bot-request";

export type ProjectFormState = {
  error?: string;
  fields?: { name?: string; url?: string; auth?: string; request?: string };
  values?: { name: string; url: string };
  done?: boolean;
};

export type CreateProjectState = ProjectFormState;

function validateNameUrl(
  name: string,
  url: string,
  kind: "url" | "websocket" | "command" = "url",
): { name?: string; url?: string } {
  const fields: { name?: string; url?: string } = {};
  if (!name) fields.name = "required";
  else if (name.length > 80) fields.name = "at most 80 characters";

  if (!url) fields.url = "required";
  else if (kind === "url") {
    try {
      const parsed = new URL(url);
      if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
        fields.url = "must be an http or https URL";
      }
    } catch {
      fields.url = "must be an absolute http or https URL";
    }
  } else if (kind === "websocket") {
    try {
      const parsed = new URL(url);
      if (parsed.protocol !== "ws:" && parsed.protocol !== "wss:") {
        fields.url = "must be a ws or wss URL";
      }
    } catch {
      fields.url = "must be an absolute ws or wss URL";
    }
  }
  return fields;
}

function adapterKind(
  adapter: string,
): "url" | "websocket" | "command" {
  if (adapter === "command") return "command";
  if (adapter === "websocket") return "websocket";
  return "url";
}

export async function createProject(
  _prev: ProjectFormState,
  formData: FormData,
): Promise<ProjectFormState> {
  const name = String(formData.get("name") ?? "").trim();
  const url = String(formData.get("url") ?? "").trim();
  const adapterRaw = String(formData.get("adapter") ?? "http").trim();
  const adapter =
    adapterRaw === "websocket" ? "websocket" : "http";
  const values = { name, url };
  const fields = validateNameUrl(name, url, adapterKind(adapter));

  if (fields.name || fields.url) {
    return { fields, values, error: "Fix the highlighted fields." };
  }

  const draft = readAuthDraft(formData);
  const authPatch = buildAuthPatch(draft, []);
  if (authPatch.error) {
    return {
      error: authPatch.error,
      fields: { auth: authPatch.error },
      values,
    };
  }

  let bot_config = mergeBotConfig(
    {},
    {
      type: adapter,
      url,
      headers: authPatch.headers,
      auth: authPatch.auth,
      clearAuth: authPatch.clearAuth,
    },
  );
  if (formData.get("request_section") === "1") {
    const applied = applyRequestDraft(bot_config, readRequestDraft(formData));
    if (!applied.ok) {
      return {
        error: applied.error,
        fields: { request: applied.error },
        values,
      };
    }
    bot_config = applied.botConfig;
  }
  if (formData.get("response_section") === "1") {
    bot_config = applyResponseDraft(bot_config, readResponseDraft(formData));
  }

  const res = await apiPost<Project>("/v1/projects", {
    name,
    bot_config,
  });

  if (!res.ok) {
    const mapped: ProjectFormState["fields"] = {};
    if (res.fields?.name) mapped.name = res.fields.name;
    if (res.fields?.bot_config) {
      mapped.url = res.fields.bot_config;
      mapped.auth = res.fields.bot_config;
    }
    return {
      error: res.error || "Could not create the project.",
      fields: Object.keys(mapped).length ? mapped : undefined,
      values,
    };
  }

  const slug = res.data.slug;
  // Secrets must land before the first check (or analysis) can use ${NAME}.
  for (const s of authPatch.secrets) {
    const put = await apiPut(
      `/v1/projects/${encodeURIComponent(slug)}/bot-secrets/${encodeURIComponent(s.name)}`,
      { value: s.value },
    );
    if (!put.ok) {
      return {
        error:
          put.error ||
          `Project created, but secret ${s.name} could not be saved. Open Edit bot and set it.`,
        fields: { auth: put.fields?.value || put.fields?.name || put.error },
        values,
      };
    }
  }

  revalidatePath("/dashboard");
  redirect(`/dashboard/projects/${slug}`);
}

export async function updateProject(
  _prev: ProjectFormState,
  formData: FormData,
): Promise<ProjectFormState> {
  const slug = String(formData.get("slug") ?? "").trim();
  const name = String(formData.get("name") ?? "").trim();
  const url = String(formData.get("url") ?? "").trim();
  const adapter = String(formData.get("adapter") ?? "http").trim();
  const values = { name, url };

  if (!slug) {
    return { error: "Missing project.", values };
  }

  const fields = validateNameUrl(name, url, adapterKind(adapter));
  if (fields.name || fields.url) {
    return { fields, values, error: "Fix the highlighted fields." };
  }

  const current = await apiGet<Project>(`/v1/projects/${encodeURIComponent(slug)}`);
  if (!current.ok) {
    return {
      error: current.error || "Could not load the project to update.",
      values,
    };
  }

  const existing =
    current.data.bot_config && typeof current.data.bot_config === "object"
      ? ({ ...current.data.bot_config } as Record<string, unknown>)
      : {};

  const draft = readAuthDraft(formData);
  const knownSecrets = formData
    .getAll("known_secret")
    .map((v) => String(v).trim().toUpperCase())
    .filter(Boolean);
  const authPatch = buildAuthPatch(draft, knownSecrets);
  if (authPatch.error) {
    return {
      error: authPatch.error,
      fields: { auth: authPatch.error },
      values,
    };
  }

  for (const s of authPatch.secrets) {
    const put = await apiPut(
      `/v1/projects/${encodeURIComponent(slug)}/bot-secrets/${encodeURIComponent(s.name)}`,
      { value: s.value },
    );
    if (!put.ok) {
      return {
        error: put.error || `Could not save secret ${s.name}.`,
        fields: { auth: put.fields?.value || put.fields?.name || put.error },
        values,
      };
    }
  }

  let bot_config = mergeBotConfig(existing, {
    type: adapter,
    url: adapter === "command" ? undefined : url,
    command: adapter === "command" ? url : undefined,
    headers: authPatch.headers,
    auth: authPatch.auth,
    clearAuth: authPatch.clearAuth,
  });
  if (formData.get("request_section") === "1") {
    const applied = applyRequestDraft(bot_config, readRequestDraft(formData));
    if (!applied.ok) {
      return {
        error: applied.error,
        fields: { request: applied.error },
        values,
      };
    }
    bot_config = applied.botConfig;
  }
  if (formData.get("response_section") === "1") {
    bot_config = applyResponseDraft(bot_config, readResponseDraft(formData));
  }

  const res = await apiPatch<Project>(`/v1/projects/${encodeURIComponent(slug)}`, {
    name,
    bot_config,
  });

  if (!res.ok) {
    const mapped: ProjectFormState["fields"] = {};
    if (res.fields?.name) mapped.name = res.fields.name;
    if (res.fields?.bot_config) mapped.url = res.fields.bot_config;
    if (res.fields?.bot_config) mapped.auth = res.fields.bot_config;
    return {
      error: res.error || "Could not update the project.",
      fields: Object.keys(mapped).length ? mapped : undefined,
      values,
    };
  }

  revalidatePath("/dashboard");
  revalidatePath(`/dashboard/projects/${slug}`);
  redirect(`/dashboard/projects/${res.data.slug}`);
}

function readAuthDraft(formData: FormData): AuthDraft {
  const modeRaw = String(formData.get("auth_mode") ?? "none").trim();
  const mode: AuthMode =
    modeRaw === "header" || modeRaw === "login" ? modeRaw : "none";

  const keys = formData.getAll("login_field_key").map(String);
  const values = formData.getAll("login_field_value").map(String);
  const secretFlags = formData.getAll("login_field_secret").map(String);
  const secretNames = formData.getAll("login_field_secret_name").map(String);
  const loginFields: LoginFieldDraft[] = keys.map((key, i) => ({
    key,
    value: values[i] ?? "",
    secret: secretFlags[i] === "1",
    secretName: secretNames[i] ?? "",
  }));

  return {
    mode,
    headerName: String(formData.get("auth_header_name") ?? ""),
    headerSecretName: String(formData.get("auth_secret_name") ?? ""),
    headerSecretValue: String(formData.get("auth_secret_value") ?? ""),
    headerPrefix: String(formData.get("auth_header_prefix") ?? ""),
    loginUrl: String(formData.get("login_url") ?? ""),
    tokenPath: String(formData.get("login_token_path") ?? ""),
    expiresInPath: String(formData.get("login_expires_in") ?? ""),
    tokenHeaderName: String(formData.get("login_token_header") ?? ""),
    tokenHeaderTemplate: String(formData.get("login_token_template") ?? ""),
    loginFields,
  };
}

function readPathLabelRows(
  formData: FormData,
  pathName: string,
  labelName: string,
): PathLabelRow[] {
  const paths = formData.getAll(pathName).map(String);
  const labels = formData.getAll(labelName).map(String);
  return paths.map((path, i) => ({ path, label: labels[i] ?? "" }));
}

function readResponseDraft(formData: FormData): ResponseDraft {
  return {
    reply: String(formData.get("response_reply") ?? ""),
    session: String(formData.get("response_session") ?? ""),
    ends: readPathLabelRows(formData, "response_end_path", "response_end_label"),
    notes: readPathLabelRows(formData, "response_note_path", "response_note_label"),
    stream: {
      text: String(formData.get("response_stream_text") ?? ""),
      event: String(formData.get("response_stream_event") ?? ""),
      done: String(formData.get("response_stream_done") ?? ""),
      idleMs: String(formData.get("response_stream_idle_ms") ?? ""),
      quietMs: String(formData.get("response_stream_quiet_ms") ?? ""),
    },
  };
}

function readRequestDraft(formData: FormData): RequestDraft {
  return {
    bodyJson: String(formData.get("request_body") ?? ""),
  };
}

export type BotSecretRow = {
  name: string;
  updated_by: string | null;
  updated_at: string;
};

export type BotSecretList = {
  secrets: BotSecretRow[];
  used: string[];
  missing: string[];
};

export type BotSecretResult =
  | { ok: true; secret?: BotSecretRow; list?: BotSecretList }
  | { ok: false; error: string; status?: number; fields?: Record<string, string> };

export async function listBotSecrets(slug: string): Promise<BotSecretResult> {
  const s = slug.trim();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiGet<BotSecretList>(
    `/v1/projects/${encodeURIComponent(s)}/bot-secrets`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not list bot secrets.",
      status: res.status,
    };
  }
  return { ok: true, list: res.data };
}

export async function putBotSecret(
  slug: string,
  name: string,
  value: string,
): Promise<BotSecretResult> {
  const s = slug.trim();
  const n = name.trim().toUpperCase();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiPut<BotSecretRow>(
    `/v1/projects/${encodeURIComponent(s)}/bot-secrets/${encodeURIComponent(n)}`,
    { value },
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not save the secret.",
      status: res.status,
      fields: res.fields,
    };
  }
  revalidatePath(`/dashboard/projects/${s}`);
  return { ok: true, secret: res.data };
}

export async function deleteBotSecret(
  slug: string,
  name: string,
): Promise<BotSecretResult> {
  const s = slug.trim();
  const n = name.trim().toUpperCase();
  if (!s) return { ok: false, error: "Missing project." };
  const res = await apiDelete(
    `/v1/projects/${encodeURIComponent(s)}/bot-secrets/${encodeURIComponent(n)}`,
  );
  if (!res.ok) {
    return {
      ok: false,
      error: res.error || "Could not delete the secret.",
      status: res.status,
    };
  }
  revalidatePath(`/dashboard/projects/${s}`);
  return { ok: true };
}

/** Re-export for the edit form's initial auth state. */
export { authDraftFromConfig };

export type DeleteProjectState = {
  error?: string;
  status?: number;
};

export async function deleteProject(
  _prev: DeleteProjectState,
  formData: FormData,
): Promise<DeleteProjectState> {
  const slug = String(formData.get("slug") ?? "").trim();
  if (!slug) return { error: "Missing project." };

  const res = await apiDelete(`/v1/projects/${encodeURIComponent(slug)}`);
  if (!res.ok) {
    return {
      error: res.error || "Could not delete the project.",
      status: res.status,
    };
  }

  revalidatePath("/dashboard");
  redirect("/dashboard");
}

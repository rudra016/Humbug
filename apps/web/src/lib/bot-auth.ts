/** Helpers for bot_config.auth / headers in the Edit bot form (hb-108). */

export type AuthMode = "none" | "header" | "login";

export type LoginFieldDraft = {
  key: string;
  value: string;
  secret: boolean;
  /** Name used when secret is true; value is saved as ${NAME}. */
  secretName: string;
};

export type AuthDraft = {
  mode: AuthMode;
  /** Static API key / token header. */
  headerName: string;
  headerSecretName: string;
  headerSecretValue: string;
  headerPrefix: string;
  /** Login-then-token. */
  loginUrl: string;
  tokenPath: string;
  expiresInPath: string;
  tokenHeaderName: string;
  tokenHeaderTemplate: string;
  loginFields: LoginFieldDraft[];
};

export const defaultAuthDraft = (): AuthDraft => ({
  mode: "none",
  headerName: "Authorization",
  headerSecretName: "API_TOKEN",
  headerSecretValue: "",
  headerPrefix: "Bearer ",
  loginUrl: "",
  tokenPath: "access_token",
  expiresInPath: "expires_in",
  tokenHeaderName: "Authorization",
  tokenHeaderTemplate: "Bearer {{token}}",
  loginFields: [
    { key: "client_id", value: "", secret: false, secretName: "" },
    {
      key: "client_secret",
      value: "",
      secret: true,
      secretName: "SHOP_CLIENT_SECRET",
    },
  ],
});

const SECRET_REF = /^\$\{([A-Z][A-Z0-9_]{0,63})\}$/;

/** Read a draft from the project's current bot_config (values never included). */
export function authDraftFromConfig(cfg: Record<string, unknown> | null | undefined): AuthDraft {
  const draft = defaultAuthDraft();
  if (!cfg || typeof cfg !== "object") return draft;

  const headers =
    cfg.headers && typeof cfg.headers === "object" && !Array.isArray(cfg.headers)
      ? (cfg.headers as Record<string, unknown>)
      : {};
  const auth =
    cfg.auth && typeof cfg.auth === "object" && !Array.isArray(cfg.auth)
      ? (cfg.auth as Record<string, unknown>)
      : null;

  if (auth?.login && typeof auth.login === "object") {
    draft.mode = "login";
    const login = auth.login as Record<string, unknown>;
    draft.loginUrl = typeof login.url === "string" ? login.url : "";
    draft.tokenPath = typeof auth.token === "string" ? auth.token : "";
    draft.expiresInPath = typeof auth.expires_in === "string" ? auth.expires_in : "";

    const body =
      login.body && typeof login.body === "object" && !Array.isArray(login.body)
        ? (login.body as Record<string, unknown>)
        : {};
    const fields: LoginFieldDraft[] = [];
    for (const [key, raw] of Object.entries(body)) {
      const value = typeof raw === "string" ? raw : "";
      const m = value.match(SECRET_REF);
      fields.push({
        key,
        value: m ? "" : value,
        secret: Boolean(m),
        secretName: m ? m[1] : guessSecretName(key),
      });
    }
    if (fields.length > 0) draft.loginFields = fields;

    // Token header: first header that references {{token}}.
    for (const [name, raw] of Object.entries(headers)) {
      if (typeof raw === "string" && raw.includes("{{token}}")) {
        draft.tokenHeaderName = name;
        draft.tokenHeaderTemplate = raw;
        break;
      }
    }
    return draft;
  }

  // Static header with a ${SECRET} (and no auth.login).
  for (const [name, raw] of Object.entries(headers)) {
    if (typeof raw !== "string") continue;
    const m = raw.match(/^(Bearer\s+)?\$\{([A-Z][A-Z0-9_]{0,63})\}$/i);
    if (!m) continue;
    draft.mode = "header";
    draft.headerName = name;
    draft.headerPrefix = m[1] ? "Bearer " : "";
    draft.headerSecretName = m[2];
    draft.headerSecretValue = "";
    return draft;
  }

  return draft;
}

function guessSecretName(fieldKey: string): string {
  const up = fieldKey
    .trim()
    .toUpperCase()
    .replace(/[^A-Z0-9]+/g, "_")
    .replace(/^_+|_+$/g, "");
  if (/^[A-Z][A-Z0-9_]{0,63}$/.test(up)) return up;
  return "BOT_SECRET";
}

/** Secret puts the form must make before PATCHing bot_config. */
export type SecretPut = { name: string; value: string };

/**
 * Build the auth/headers patch and any new secret values from the draft.
 * setSecrets are names already stored (so an empty value means “keep”).
 * Returns an error string when the draft is incomplete.
 */
export function buildAuthPatch(
  draft: AuthDraft,
  setSecrets: string[] = [],
): {
  error?: string;
  secrets: SecretPut[];
  headers: Record<string, string> | null;
  auth: Record<string, unknown> | null;
  clearAuth: boolean;
} {
  const secrets: SecretPut[] = [];
  const known = new Set(setSecrets.map((n) => n.toUpperCase()));

  if (draft.mode === "none") {
    return { secrets, headers: null, auth: null, clearAuth: true };
  }

  if (draft.mode === "header") {
    const headerName = draft.headerName.trim();
    const secretName = draft.headerSecretName.trim().toUpperCase();
    if (!headerName) return { error: "Enter the header name.", secrets, headers: null, auth: null, clearAuth: false };
    if (!/^[A-Z][A-Z0-9_]{0,63}$/.test(secretName)) {
      return {
        error: "Secret name: capital letters, digits and _, starting with a letter.",
        secrets,
        headers: null,
        auth: null,
        clearAuth: false,
      };
    }
    const value = draft.headerSecretValue;
    if (value.trim()) {
      secrets.push({ name: secretName, value });
    } else if (!known.has(secretName)) {
      return {
        error: `Enter a value for ${secretName} (or save it first).`,
        secrets,
        headers: null,
        auth: null,
        clearAuth: false,
      };
    }
    const prefix = draft.headerPrefix;
    return {
      secrets,
      headers: { [headerName]: `${prefix}\${${secretName}}` },
      auth: null,
      clearAuth: true,
    };
  }

  // login
  const loginUrl = draft.loginUrl.trim();
  if (!loginUrl) {
    return { error: "Enter the login URL.", secrets, headers: null, auth: null, clearAuth: false };
  }
  try {
    const u = new URL(loginUrl);
    if (u.protocol !== "http:" && u.protocol !== "https:") {
      return { error: "Login URL must be http or https.", secrets, headers: null, auth: null, clearAuth: false };
    }
  } catch {
    return { error: "Login URL must be an absolute http or https URL.", secrets, headers: null, auth: null, clearAuth: false };
  }

  const body: Record<string, string> = {};
  for (const field of draft.loginFields) {
    const key = field.key.trim();
    if (!key) continue;
    if (field.secret) {
      const secretName = field.secretName.trim().toUpperCase();
      if (!/^[A-Z][A-Z0-9_]{0,63}$/.test(secretName)) {
        return {
          error: `Secret name for ${key}: capital letters, digits and _, starting with a letter.`,
          secrets,
          headers: null,
          auth: null,
          clearAuth: false,
        };
      }
      if (field.value.trim()) {
        secrets.push({ name: secretName, value: field.value });
      } else if (!known.has(secretName)) {
        return {
          error: `Enter a value for ${secretName} (or save it first).`,
          secrets,
          headers: null,
          auth: null,
          clearAuth: false,
        };
      }
      body[key] = `\${${secretName}}`;
    } else {
      if (!field.value.trim()) {
        return { error: `Enter a value for ${key}.`, secrets, headers: null, auth: null, clearAuth: false };
      }
      body[key] = field.value;
    }
  }
  if (Object.keys(body).length === 0) {
    return { error: "Add at least one login field.", secrets, headers: null, auth: null, clearAuth: false };
  }

  const auth: Record<string, unknown> = {
    login: { url: loginUrl, body },
  };
  const tokenPath = draft.tokenPath.trim();
  if (tokenPath) auth.token = tokenPath;
  const expires = draft.expiresInPath.trim();
  if (expires) auth.expires_in = expires;

  const headers: Record<string, string> = {};
  if (tokenPath) {
    const hName = draft.tokenHeaderName.trim() || "Authorization";
    const tmpl = draft.tokenHeaderTemplate.trim() || "Bearer {{token}}";
    headers[hName] = tmpl;
  }

  return { secrets, headers, auth, clearAuth: false };
}

/**
 * Merge type/url and auth into the existing bot_config without dropping
 * unrelated keys (start/say/end/response/…).
 */
export function mergeBotConfig(
  existing: Record<string, unknown>,
  patch: {
    type: string;
    url?: string;
    command?: string;
    headers: Record<string, string> | null;
    auth: Record<string, unknown> | null;
    clearAuth: boolean;
  },
): Record<string, unknown> {
  const next: Record<string, unknown> = { ...existing, type: patch.type };

  if (patch.type === "command") {
    next.command = patch.command;
    delete next.url;
  } else {
    next.url = patch.url;
    delete next.command;
  }

  const headers =
    next.headers && typeof next.headers === "object" && !Array.isArray(next.headers)
      ? { ...(next.headers as Record<string, unknown>) }
      : {};

  // Drop previous managed auth header that pointed at {{token}} or ${…} under common names.
  if (patch.clearAuth || patch.headers) {
    for (const [k, v] of Object.entries(headers)) {
      if (typeof v !== "string") continue;
      if (v.includes("{{token}}") || SECRET_REF.test(v) || /Bearer\s+\$\{/i.test(v)) {
        delete headers[k];
      }
    }
  }

  if (patch.headers) {
    Object.assign(headers, patch.headers);
  }

  if (Object.keys(headers).length > 0) next.headers = headers;
  else delete next.headers;

  if (patch.clearAuth) {
    delete next.auth;
  } else if (patch.auth) {
    next.auth = patch.auth;
  }

  // Login bots usually return JSON with a reply field; keep an existing response,
  // otherwise set a sensible default so Test connection can find the text.
  if (patch.auth && !next.response) {
    next.response = { reply: "reply" };
  }

  return next;
}

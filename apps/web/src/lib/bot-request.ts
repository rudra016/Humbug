/** Edit-bot draft for bot_config.say.body (HTTP request template). */

export type RequestDraft = {
  /** JSON text for say.body. Empty means the built-in default (no say step). */
  bodyJson: string;
};

export const defaultRequestDraft = (): RequestDraft => ({ bodyJson: "" });

export type RequestPreset = {
  id: string;
  label: string;
  /** null clears say.body (built-in default). */
  body: Record<string, unknown> | null;
};

/** Common shapes Test connection also probes (hb-153 / hb-154). */
export const REQUEST_PRESETS: RequestPreset[] = [
  {
    id: "default",
    label: "Default",
    body: null,
  },
  {
    id: "message",
    label: "{message}",
    body: { message: "{{message}}" },
  },
  {
    id: "input",
    label: "{input}",
    body: { input: "{{message}}" },
  },
  {
    id: "query",
    label: "{query}",
    body: { query: "{{message}}" },
  },
  {
    id: "prompt",
    label: "{prompt}",
    body: { prompt: "{{message}}" },
  },
  {
    id: "openai",
    label: "OpenAI messages",
    body: { messages: "{{history}}" },
  },
];

export const PREVIEW_MESSAGE = "Hi, what can you help me with?";

export function requestDraftFromConfig(
  cfg: Record<string, unknown> | null | undefined,
): RequestDraft {
  const draft = defaultRequestDraft();
  const say = cfg?.say;
  if (!say || typeof say !== "object" || Array.isArray(say)) return draft;
  const body = (say as Record<string, unknown>).body;
  if (body === undefined) return draft;
  try {
    draft.bodyJson = JSON.stringify(body, null, 2);
  } catch {
    draft.bodyJson = "";
  }
  return draft;
}

export function presetJson(preset: RequestPreset): string {
  if (preset.body == null) return "";
  return JSON.stringify(preset.body, null, 2);
}

/**
 * Preview of the body Humbug would send on the first say of a connection check.
 * Mirrors packages/core/bot fill() for {{message}}, {{history}}, {{session}},
 * {{turn}}, {{caller}}.
 */
export function previewRequestBody(
  bodyJson: string,
  message = PREVIEW_MESSAGE,
): { ok: true; json: string } | { ok: false; error: string } {
  const trimmed = bodyJson.trim();
  const tmpl: unknown = trimmed
    ? (() => {
        try {
          return JSON.parse(trimmed) as unknown;
        } catch {
          return null;
        }
      })()
    : {
        message: "{{message}}",
        history: "{{history}}",
        session: "{{session}}",
      };
  if (tmpl === null) {
    return { ok: false, error: "Request body must be valid JSON." };
  }
  const vars: Record<string, unknown> = {
    message,
    turn: 1,
    session: "",
    caller: "humbug-check",
    history: [{ role: "user", content: message }],
  };
  try {
    const filled = fillTemplate(tmpl, vars);
    return { ok: true, json: JSON.stringify(filled, null, 2) };
  } catch (e) {
    return {
      ok: false,
      error: e instanceof Error ? e.message : "Could not build preview.",
    };
  }
}

/**
 * Merge Request draft into bot_config. Empty bodyJson clears say.body (and
 * drops say when nothing else remains) so the HTTP default is restored.
 */
export function applyRequestDraft(
  botConfig: Record<string, unknown>,
  draft: RequestDraft,
): { ok: true; botConfig: Record<string, unknown> } | { ok: false; error: string } {
  const next = { ...botConfig };
  const trimmed = draft.bodyJson.trim();
  if (!trimmed) {
    const say = next.say;
    if (say && typeof say === "object" && !Array.isArray(say)) {
      const rest = { ...(say as Record<string, unknown>) };
      delete rest.body;
      if (Object.keys(rest).length === 0) delete next.say;
      else next.say = rest;
    }
    return { ok: true, botConfig: next };
  }

  let body: unknown;
  try {
    body = JSON.parse(trimmed);
  } catch {
    return { ok: false, error: "Request body must be valid JSON." };
  }
  if (body === null || typeof body !== "object") {
    return { ok: false, error: "Request body must be a JSON object or array." };
  }

  const prev =
    next.say && typeof next.say === "object" && !Array.isArray(next.say)
      ? { ...(next.say as Record<string, unknown>) }
      : {};
  prev.body = body;
  next.say = prev;
  return { ok: true, botConfig: next };
}

function fillTemplate(tmpl: unknown, vars: Record<string, unknown>): unknown {
  if (Array.isArray(tmpl)) {
    return tmpl.map((v) => fillTemplate(v, vars));
  }
  if (tmpl && typeof tmpl === "object") {
    const out: Record<string, unknown> = {};
    for (const [k, v] of Object.entries(tmpl as Record<string, unknown>)) {
      out[k] = fillTemplate(v, vars);
    }
    return out;
  }
  if (typeof tmpl === "string") {
    const whole = /^\{\{(\w+)\}\}$/.exec(tmpl);
    if (whole) {
      return Object.prototype.hasOwnProperty.call(vars, whole[1])
        ? vars[whole[1]]
        : "";
    }
    return tmpl.replace(/\{\{(\w+)\}\}/g, (_, name: string) => {
      if (!Object.prototype.hasOwnProperty.call(vars, name)) return "";
      return toText(vars[name]);
    });
  }
  return tmpl;
}

function toText(v: unknown): string {
  if (v == null) return "";
  if (typeof v === "string") return v;
  if (typeof v === "number" || typeof v === "boolean") return String(v);
  try {
    return JSON.stringify(v);
  } catch {
    return String(v);
  }
}

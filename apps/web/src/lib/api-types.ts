/** Client-safe API shapes and helpers (no server-only). */

export type Me = {
  user: { id: string; email: string | null; name: string | null; image_url: string | null };
  workspace: { id: string; name: string; slug: string | null; role: string } | null;
};

export type BotAdapter = "http" | "chat_completions" | "websocket" | "command";

export type BotConfig = {
  type: BotAdapter;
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
  event: "login" | "start" | "say" | "end" | string;
  status: number;
  latency_ms: number;
  /** When the first word arrived (streamed replies). */
  first_word_ms?: number;
  /** Stream event count when the reply was streamed. */
  events?: number;
  /** Where Humbug found the reply when response.reply is unset. */
  reply_path?: string;
  reply: string;
  ended?: string;
  notes?: string[];
  error?: string;
  raw?: string;
};

/** When the default say body was refused, a template the bot answered (hb-153). */
export type SuggestedBody = {
  body: unknown;
  reply: string;
  status: number;
};

export type CheckResult = {
  ok: boolean;
  problem?: string;
  suggested_body?: SuggestedBody;
  steps: CheckStep[];
};

export function adapterLabel(config: BotConfig | null | undefined): string {
  if (!config?.type) return "unknown";
  if (config.type === "http") return "HTTP";
  if (config.type === "chat_completions") return "Chat completions";
  if (config.type === "websocket") return "WebSocket";
  if (config.type === "command") return "Command";
  return config.type;
}

export type ProviderId = "anthropic" | "openai" | "gemini" | "groq";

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
  { id: "groq", label: "Groq" },
];

export function isProviderId(value: string): value is ProviderId {
  return PROVIDERS.some((p) => p.id === value);
}

/** POST /v1/provider-keys/{provider}/check */
export type ProviderKeyCheck =
  | { ok: true; models: string[] }
  | { ok: false; error: string };

/** GET /v1/models — docs/api.md Models */
export type OfferedModel = {
  family: string;
  model: string;
  /** Workspace can run it now (own key or platform). */
  key: boolean;
  default: boolean;
  local?: boolean;
};

export type ModelsResponse = {
  plan: string;
  separation: "none" | "model" | "maker" | string;
  caller: OfferedModel[];
  validator: OfferedModel[];
  analysis: OfferedModel[];
};

/** Encode family+model for a single <select> value. */
export function modelChoiceValue(m: Pick<OfferedModel, "family" | "model">): string {
  return `${m.family}::${m.model}`;
}

export function parseModelChoice(
  value: string,
): { family: string; model: string } | null {
  const i = value.indexOf("::");
  if (i <= 0) return null;
  const family = value.slice(0, i).trim();
  const model = value.slice(i + 2).trim();
  if (!family || !model) return null;
  return { family, model };
}

export function modelChoiceLabel(m: OfferedModel): string {
  const fam =
    PROVIDERS.find((p) => p.id === m.family)?.label ?? m.family;
  const bits = [`${fam} · ${m.model}`];
  if (!m.key) bits.push("(no key)");
  if (m.local) bits.push("(local)");
  return bits.join(" ");
}

/** GET /v1/usage — docs/api.md Plans and usage */
export type KeySource = "workspace" | "platform";

export type UsageRow = {
  provider: string;
  key_source: KeySource | string;
  calls: number;
  input_tokens: number;
  output_tokens: number;
};

export type UsageSummary = {
  plan: string;
  allowance: { cap: number; used: number };
  platform_providers: string[];
  /** null: none available, or the platform allowance is used. */
  sources: Partial<Record<ProviderId | string, KeySource | null>>;
  usage: UsageRow[];
};

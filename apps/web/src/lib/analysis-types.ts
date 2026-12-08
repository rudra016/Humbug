/** docs/api.md — Project analysis */

export type AnalysisStatus = "queued" | "running" | "done" | "failed";

export type AnalysisModelRef = {
  family: string;
  model: string;
};

export type AnalysisProbe = {
  conversation: number;
  /** Empty string is the bot's opening line. */
  message: string;
  reply: string;
  error?: string;
  latency_ms: number;
  /** When the first streamed word arrived. */
  first_word_ms?: number;
  at: string;
};

export type ProfileAction = {
  name: string;
  description: string;
  needs_confirmation: boolean;
};

export type ProfileArchetype = {
  archetype: string;
  why: string;
};

export type BotProfile = {
  summary: string;
  purpose: string;
  audience: string;
  actions: ProfileAction[];
  facts: string[];
  limits: string[];
  handoff: string;
  tone: string;
  jargon: string[];
  risks: string[];
  archetypes: ProfileArchetype[];
};

export type Analysis = {
  id: string;
  version: number;
  status: AnalysisStatus | string;
  model: AnalysisModelRef;
  probes: AnalysisProbe[];
  profile: BotProfile | null;
  error: string | null;
  input_tokens: number;
  output_tokens: number;
  created_at: string;
  started_at: string | null;
  finished_at: string | null;
};

export function isActiveAnalysis(status: string | undefined | null): boolean {
  return status === "queued" || status === "running";
}

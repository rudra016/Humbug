import type { PersonaId } from "@humbug/faces";

/** Matches the runs table / hb-9 transcript shape. */
export type RunStatus = "queued" | "running" | "done" | "failed" | "cancelled";

export type Turn = {
  role: "persona" | "bot";
  text: string;
  at: string;
  /** Bot turns only. */
  latency_ms?: number;
};

export type RunPersona = {
  id: string;
  archetype: string;
  name: string;
  face: PersonaId;
};

export type Run = {
  id: string;
  persona: RunPersona;
  repeat_index: number;
  status: RunStatus;
  transcript: Turn[];
  input_tokens: number;
  output_tokens: number;
  cost_microusd: number;
  error: string | null;
  started_at: string | null;
  finished_at: string | null;
};

export type ValidatorId =
  | "understanding"
  | "only_asked"
  | "same_actions"
  | "plain_language";

export type ScoreVerdict = "PASS" | "FAIL" | "SAME" | "DIFFERENT" | null;

export type Score = {
  validator: ValidatorId;
  verdict: ScoreVerdict;
  value: number | null;
  reason: string;
  evidence: { turn?: number; quote?: string };
};

export type RunView = {
  run: Run;
  scores: Score[];
};

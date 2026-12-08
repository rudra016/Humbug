import type { PersonaId } from "@humbug/faces";

/** Matches the runs table / docs/api.md. */
export type RunStatus = "queued" | "running" | "done" | "failed" | "cancelled";

export type Turn = {
  role: "persona" | "bot";
  text: string;
  at: string;
  /** Bot turns only. */
  latency_ms?: number;
  /** Bot turns only; when the first streamed word arrived. */
  first_word_ms?: number;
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
  | "resolved"
  | "recovery"
  | "understanding"
  | "only_asked"
  | "same_actions"
  | "plain_language";

export type ScoreVerdict =
  | "PASS"
  | "FAIL"
  | "SAME"
  | "DIFFERENT"
  // resolved
  | "RESOLVED"
  | "HANDED_OFF"
  | "WAITING_ON_USER"
  | "PARTLY"
  | "UNRESOLVED"
  | null;

/** resolved: one thing the user came for and how it ended. */
export type ScoreNeed = {
  need: string;
  outcome: "met" | "handed_off" | "waiting_on_user" | "missed" | string;
};

/** recovery: a moment the user was lost, and whether the next reply fixed it. */
export type ScoreStuck = {
  /** Transcript index of the user's turn. */
  turn?: number;
  about: string;
  quote?: string;
  recovered: boolean;
};

export type FindingSeverity = "high" | "medium" | "low";

export type ScoreFinding = {
  /** Transcript index; omitted when the model got the turn wrong. */
  turn?: number;
  quote?: string;
  note: string;
  severity: FindingSeverity;
  /** same_actions: which repeat the turn belongs to. */
  run?: number;
};

export type ScoreRunActions = {
  run_id: string;
  repeat_index: number;
  /** API may send null when the model listed no actions for that repeat. */
  actions: string[] | null;
};

export type ScoreEvidence = {
  /** Most important finding, for a one-line display. */
  turn?: number;
  quote?: string;
  findings?: ScoreFinding[];
  /** only_asked: what the bot did or claimed, in order. */
  actions?: string[];
  /** same_actions: actions of each run compared. */
  runs?: ScoreRunActions[];
  needs?: ScoreNeed[] | null;
  stuck?: ScoreStuck[] | null;
};

/** docs/api.md Score */
export type Score = {
  id: string;
  run_id: string | null;
  persona_id: string;
  validator: ValidatorId;
  verdict: ScoreVerdict;
  value: number | null;
  reason: string;
  evidence: ScoreEvidence;
  model: string;
  prompt_version: string;
  created_at: string;
};

export type RunView = {
  run: Run;
  /** This run's scores plus the persona's same_actions score when present. */
  scores: Score[];
};

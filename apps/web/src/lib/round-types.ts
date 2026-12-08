import type { PersonaId } from "@humbug/faces";
import type { RunStatus } from "@/lib/run-types";

/** docs/api.md Round */
export type RoundStatus =
  | "pending"
  | "running"
  | "scoring"
  | "done"
  | "failed"
  | "cancelled";

export type RoundModelRef = {
  family: string;
  model: string;
};

/** @deprecated prefer RoundModelRef */
export type RoundCaller = RoundModelRef;

export type RoundCounts = {
  queued: number;
  running: number;
  done: number;
  failed: number;
  cancelled: number;
};

export type Round = {
  id: string;
  label: string;
  status: RoundStatus | string;
  repeats: number;
  max_turns: number;
  caller: RoundModelRef;
  /** Scoring model; different family from caller. */
  validator?: RoundModelRef | null;
  counts: RoundCounts;
  total: number;
  created_at: string;
  started_at: string | null;
  finished_at: string | null;
  /** Round this one rechecks (plan.md 7a). */
  recheck_of?: string | null;
  recheck_of_label?: string | null;
  baseline_persona_id?: string | null;
};

export type RoundList = { rounds: Round[] };

export type RunSummaryPersona = {
  id: string;
  archetype: string;
  name: string;
  face: PersonaId | number;
};

export type RunSummary = {
  id: string;
  persona: RunSummaryPersona;
  repeat_index: number;
  status: RunStatus | string;
  turns: number;
  input_tokens: number;
  output_tokens: number;
  error: string | null;
  started_at: string | null;
  finished_at: string | null;
};

/** docs/api.md Share — read-only link for a round report. */
export type RoundShare = {
  token: string;
  path: string;
  created_at: string;
};

export type RoundDetail = Round & {
  runs: RunSummary[];
  share?: RoundShare | null;
};

/** GET /public/reports/{token} */
export type PublicRoundReport = {
  project: { name: string };
  round: Round;
  personas: PersonaReport[];
  runs: RunSummary[];
  shared_at: string;
};

export type ReportIssue = {
  /** null for same_actions findings that name no run. */
  run_id: string | null;
  repeat_index: number | null;
  validator: string;
  /** null when the model didn't name a turn (JSON null, not omitted). */
  turn: number | null;
  quote?: string | null;
  note: string;
  severity: "high" | "medium" | "low";
};

export type PersonaReport = {
  persona: {
    id: string;
    archetype: string;
    name: string;
    face: number;
  };
  runs: number;
  done: number;
  scored: boolean;
  /** The worst run's (plan.md section 7). */
  resolved?: ResolvedVerdict | null;
  understanding: number | null;
  only_asked: "PASS" | "FAIL" | null;
  recovery?: "PASS" | "FAIL" | null;
  same_actions: "SAME" | "DIFFERENT" | null;
  /** Rounds scored before resolved and recovery. */
  plain_language: "PASS" | "FAIL" | null;
  issues: ReportIssue[];
  /** Each run's own scores, by repeat (docs/api.md PersonaReport). */
  run_results?: RunResult[];
};

export type ResolvedVerdict = "RESOLVED" | "HANDED_OFF" | "WAITING_ON_USER" | "PARTLY" | "UNRESOLVED";

/** One run's own scores. result is null until the run is scored. */
export type RunResult = {
  run_id: string;
  repeat_index: number;
  result: "pass" | "fail" | null;
  resolved?: ResolvedVerdict | null;
  recovery?: "PASS" | "FAIL" | null;
  understanding: number | null;
  only_asked: "PASS" | "FAIL" | null;
  plain_language: "PASS" | "FAIL" | null;
  worst: "high" | "medium" | "low" | null;
  /** Validators that couldn't score this run. */
  errors: number;
};

export type ReportError = {
  persona_id?: string | null;
  /** null for same_actions, or when no validator could run. */
  run_id: string | null;
  validator: string;
  error: string;
};

export type RoundReport = {
  round: Round;
  personas: PersonaReport[];
  errors: ReportError[];
};

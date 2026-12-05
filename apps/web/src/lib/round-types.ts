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

export type RoundDetail = Round & { runs: RunSummary[] };

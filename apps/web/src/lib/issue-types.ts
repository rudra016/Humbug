/** docs/api.md Issues — project-tracked problems (not PersonaReport.issues). */

export type IssueSeverity = "high" | "medium" | "low";
export type IssueStatus = "open" | "fixed" | "dismissed";
export type IssueCause =
  | "prompt"
  | "tool"
  | "data"
  | "test_artifact"
  | "unknown";

export type IssuePersona = {
  id: string;
  archetype: string;
  name: string;
  face: number;
};

export type Issue = {
  id: string;
  title: string;
  summary: string;
  severity: IssueSeverity | string;
  cause: IssueCause | string;
  status: IssueStatus | string;
  dismissed_reason: string | null;
  first_round_id: string | null;
  last_round_id: string | null;
  last_round_label: string | null;
  fixed_round_id: string | null;
  personas: IssuePersona[];
  evidence_count: number;
  model: string;
  prompt_version: string;
  created_at: string;
  updated_at: string;
  /** Only on GET /rounds/{id}/issues. */
  in_round?: "found" | "fixed";
};

export type IssueEvidence = {
  id: string;
  round_id: string;
  round_label: string;
  run_id: string | null;
  repeat_index: number | null;
  persona: IssuePersona;
  turn: number | null;
  quote: string;
  note: string;
  validator: string | null;
};

export type IssueList = { issues: Issue[] };
export type IssueDetail = { issue: Issue; evidence: IssueEvidence[] };

export const CAUSE_LABEL: Record<string, string> = {
  prompt: "System prompt",
  tool: "Tool",
  data: "Data",
  test_artifact: "Test artifact",
  unknown: "Unknown",
};

export const SEVERITY_LABEL: Record<string, string> = {
  high: "High",
  medium: "Medium",
  low: "Low",
};

export function causeLabel(cause: string): string {
  return CAUSE_LABEL[cause] ?? cause;
}

export function severityLabel(severity: string): string {
  return SEVERITY_LABEL[severity] ?? severity;
}

/** docs/api.md Compare — recheck vs the round it rechecks. */
export type CompareChange =
  | "fixed"
  | "still_there"
  | "new"
  | "not_confirmed"
  | "not_rechecked";

export type CompareRoundRef = {
  id: string;
  label: string;
  status: string;
  baseline_persona_id: string | null;
};

/** Run counts for personas that showed the issue and ran again (docs/api.md Compare). */
export type CompareIssueRuns = {
  before_hits: number;
  before_runs: number;
  after_hits: number;
  after_runs: number;
  /** Chance of a lucky miss when after_hits is 0; omitted otherwise. */
  luck?: number | null;
};

export type CompareIssue = Issue & {
  change: CompareChange | string;
  before_count: number;
  after_count: number;
  /** Present when a rerun (not baseline) persona showed this issue before. */
  runs?: CompareIssueRuns | null;
  /** Plain-English line for the run counts and what stops a fix. */
  note?: string | null;
};

export type CompareSide = {
  runs: number;
  passed: number;
  failed: number;
  result: "pass" | "fail" | "mixed" | null;
  resolved: string | null;
  findings: number;
};

export type ComparePersona = {
  persona: IssuePersona;
  baseline: boolean;
  before: CompareSide | null;
  after: CompareSide | null;
};

export type CompareSummary = {
  fixed: number;
  still_there: number;
  new: number;
  not_confirmed: number;
  not_rechecked: number;
};

export type Compare = {
  before: CompareRoundRef;
  after: CompareRoundRef;
  issues: CompareIssue[];
  personas: ComparePersona[];
  summary: CompareSummary;
};

export const CHANGE_LABEL: Record<string, string> = {
  fixed: "Fixed",
  still_there: "Still there",
  new: "New",
  not_confirmed: "Not confirmed",
  not_rechecked: "Not rechecked",
};

export function changeLabel(change: string): string {
  return CHANGE_LABEL[change] ?? change;
}

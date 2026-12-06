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

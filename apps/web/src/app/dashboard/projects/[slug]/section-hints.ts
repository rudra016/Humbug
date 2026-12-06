/**
 * Project page sections, in setup order, and what the sidebar says about each.
 * Shared by the server page (first section, first hints) and the client shell.
 * Issues sits after Rounds (plan.md 7a); it is not part of firstUnfinished.
 */

export const SECTIONS = [
  "bot",
  "analysis",
  "personas",
  "rounds",
  "issues",
  "agent",
] as const;
export type SectionId = (typeof SECTIONS)[number];

export type Hint = { text: string; warn?: boolean };

/** Where the project is in its setup. The shell keeps this current. */
export type Progress = {
  /** The bot has an endpoint or command. */
  target: boolean;
  adapter: string;
  /** A connection test passed in this visit. */
  connected: boolean;
  analysis: string | null;
  personas: number;
  /** Personas are being written by the analysis. */
  generating: boolean;
  rounds: number;
  /** Open issues (sidebar hint). */
  issuesOpen: number;
  /** Any open issue is high severity. */
  issuesHigh: boolean;
};

export function isSectionId(v: unknown): v is SectionId {
  return typeof v === "string" && (SECTIONS as readonly string[]).includes(v);
}

/** The section a project should open on: its first unfinished step. */
export function firstUnfinished(p: Progress): SectionId {
  if (p.personas > 0) return "rounds";
  if (!p.target) return "bot";
  if (p.analysis === "done") return "personas";
  if (p.analysis) return "analysis"; // queued, running or failed
  return "bot"; // a new project: check the connection first
}

export function hintFor(id: SectionId, p: Progress): Hint {
  switch (id) {
    case "bot":
      if (!p.target) return { text: "Not set", warn: true };
      if (p.connected || p.analysis === "done") return { text: "Connected" };
      return { text: p.adapter };
    case "analysis":
      if (p.analysis === "done") return { text: "Done" };
      if (p.analysis === "queued" || p.analysis === "running") return { text: "Running" };
      if (p.analysis === "failed") return { text: "Failed", warn: true };
      return { text: "Not run", warn: true };
    case "personas":
      if (p.generating && p.personas === 0) return { text: "Writing" };
      if (p.personas === 0) return { text: "None", warn: true };
      return { text: String(p.personas) };
    case "rounds":
      if (p.rounds === 0) return { text: "None yet" };
      return { text: p.rounds === 1 ? "1 round" : `${p.rounds} rounds` };
    case "issues":
      if (p.issuesOpen === 0) return { text: "None open" };
      return {
        text: p.issuesOpen === 1 ? "1 open" : `${p.issuesOpen} open`,
        warn: p.issuesHigh,
      };
    case "agent":
      return { text: "Tokens" };
  }
}

/** Sidebar open-issue counts from a list of issues. */
export function issuesProgress(issues: { status: string; severity: string }[]): {
  issuesOpen: number;
  issuesHigh: boolean;
} {
  const open = issues.filter((i) => i.status === "open");
  return {
    issuesOpen: open.length,
    issuesHigh: open.some((i) => i.severity === "high"),
  };
}

/**
 * Project page sections, in setup order, and what the sidebar says about each.
 * Shared by the server page (first section, first hints) and the client shell.
 */

export const SECTIONS = ["bot", "analysis", "personas", "rounds"] as const;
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
  }
}

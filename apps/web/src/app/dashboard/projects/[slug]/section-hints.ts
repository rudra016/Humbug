/** Sidebar sections and their status hints. Shared by the server page and client sections. */

export const SECTIONS = ["rounds", "bot", "analysis", "personas"] as const;
export type SectionId = (typeof SECTIONS)[number];

export type Hint = { text: string; warn?: boolean };

export function isSectionId(v: unknown): v is SectionId {
  return typeof v === "string" && (SECTIONS as readonly string[]).includes(v);
}

/** Hint helpers shared by the server page and the client sections. */
export function roundsHint(count: number): Hint {
  if (count === 0) return { text: "None yet" };
  return { text: count === 1 ? "1 round" : `${count} rounds` };
}

export function analysisHint(status: string | null | undefined): Hint {
  if (status === "done") return { text: "Done" };
  if (status === "queued" || status === "running") return { text: "Running" };
  if (status === "failed") return { text: "Failed", warn: true };
  return { text: "Not run", warn: true };
}

export function personasHint(count: number, generating: boolean): Hint {
  if (generating && count === 0) return { text: "Writing" };
  if (count === 0) return { text: "None", warn: true };
  return { text: String(count) };
}

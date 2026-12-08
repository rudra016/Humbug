/** Edit-bot draft for bot_config.response (reply, session, ends, notes). */

export type PathLabelRow = { path: string; label: string };

export type ResponseDraft = {
  reply: string;
  session: string;
  ends: PathLabelRow[];
  notes: PathLabelRow[];
};

export const defaultResponseDraft = (): ResponseDraft => ({
  reply: "",
  session: "",
  ends: [],
  notes: [],
});

export function responseDraftFromConfig(
  cfg: Record<string, unknown> | null | undefined,
): ResponseDraft {
  const draft = defaultResponseDraft();
  const response = cfg?.response;
  if (!response || typeof response !== "object" || Array.isArray(response)) {
    return draft;
  }
  const r = response as Record<string, unknown>;
  if (typeof r.reply === "string") draft.reply = r.reply;
  if (typeof r.session === "string") draft.session = r.session;
  draft.ends = mapToRows(r.ends);
  draft.notes = mapToRows(r.notes);
  return draft;
}

function mapToRows(v: unknown): PathLabelRow[] {
  if (!v || typeof v !== "object" || Array.isArray(v)) return [];
  return Object.entries(v as Record<string, unknown>).map(([path, label]) => ({
    path,
    label: typeof label === "string" ? label : String(label ?? ""),
  }));
}

function rowsToMap(
  rows: PathLabelRow[],
  /** Used when the path is set but the label is blank (hb-130). */
  emptyLabel = "",
): Record<string, string> | undefined {
  const out: Record<string, string> = {};
  for (const row of rows) {
    const path = row.path.trim();
    if (!path) continue;
    const label = row.label.trim();
    out[path] = label || emptyLabel;
  }
  return Object.keys(out).length > 0 ? out : undefined;
}

/**
 * Merge Response draft into bot_config. Keeps unrelated response keys
 * (for example stream). Empty reply/session/ends/notes clear those keys.
 */
export function applyResponseDraft(
  botConfig: Record<string, unknown>,
  draft: ResponseDraft,
): Record<string, unknown> {
  const next = { ...botConfig };
  const prev =
    next.response && typeof next.response === "object" && !Array.isArray(next.response)
      ? { ...(next.response as Record<string, unknown>) }
      : {};

  const reply = draft.reply.trim();
  if (reply) prev.reply = reply;
  else delete prev.reply;

  const session = draft.session.trim();
  if (session) prev.session = session;
  else delete prev.session;

  // Blank end labels default to "ended" so a truthy path still closes the chat.
  const ends = rowsToMap(draft.ends, "ended");
  if (ends) prev.ends = ends;
  else delete prev.ends;

  const notes = rowsToMap(draft.notes);
  if (notes) prev.notes = notes;
  else delete prev.notes;

  if (Object.keys(prev).length > 0) next.response = prev;
  else delete next.response;

  return next;
}

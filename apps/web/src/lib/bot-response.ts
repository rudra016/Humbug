/** Edit-bot draft for bot_config.response (reply, session, ends, notes, stream). */

export type PathLabelRow = { path: string; label: string };

export type StreamDraft = {
  text: string;
  event: string;
  done: string;
  /** Empty string means leave the default idle (30s). */
  idleMs: string;
  /** WebSocket quiet gap in ms; empty means default 2000. */
  quietMs: string;
};

export type ResponseDraft = {
  reply: string;
  session: string;
  ends: PathLabelRow[];
  notes: PathLabelRow[];
  stream: StreamDraft;
};

export const defaultStreamDraft = (): StreamDraft => ({
  text: "",
  event: "",
  done: "",
  idleMs: "",
  quietMs: "",
});

export const defaultResponseDraft = (): ResponseDraft => ({
  reply: "",
  session: "",
  ends: [],
  notes: [],
  stream: defaultStreamDraft(),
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
  draft.stream = streamDraftFromConfig(r.stream);
  return draft;
}

function streamDraftFromConfig(v: unknown): StreamDraft {
  const draft = defaultStreamDraft();
  if (!v || typeof v !== "object" || Array.isArray(v)) return draft;
  const s = v as Record<string, unknown>;
  if (typeof s.text === "string") draft.text = s.text;
  if (typeof s.event === "string") draft.event = s.event;
  if (typeof s.done === "string") draft.done = s.done;
  if (typeof s.idle_ms === "number" && Number.isFinite(s.idle_ms) && s.idle_ms > 0) {
    draft.idleMs = String(Math.round(s.idle_ms));
  } else if (typeof s.idle_ms === "string" && s.idle_ms.trim()) {
    draft.idleMs = s.idle_ms.trim();
  }
  if (typeof s.quiet_ms === "number" && Number.isFinite(s.quiet_ms) && s.quiet_ms > 0) {
    draft.quietMs = String(Math.round(s.quiet_ms));
  } else if (typeof s.quiet_ms === "string" && s.quiet_ms.trim()) {
    draft.quietMs = s.quiet_ms.trim();
  }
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

  const stream = streamFromDraft(draft.stream);
  if (stream) prev.stream = stream;
  else delete prev.stream;

  if (Object.keys(prev).length > 0) next.response = prev;
  else delete next.response;

  return next;
}

function streamFromDraft(draft: StreamDraft): Record<string, unknown> | undefined {
  const out: Record<string, unknown> = {};
  const text = draft.text.trim();
  if (text) out.text = text;
  const event = draft.event.trim();
  if (event) out.event = event;
  const done = draft.done.trim();
  if (done) out.done = done;
  const idleRaw = draft.idleMs.trim();
  if (idleRaw) {
    const idle = Number(idleRaw);
    if (Number.isFinite(idle) && idle > 0) out.idle_ms = Math.round(idle);
  }
  const quietRaw = draft.quietMs.trim();
  if (quietRaw) {
    const quiet = Number(quietRaw);
    if (Number.isFinite(quiet) && quiet > 0) out.quiet_ms = Math.round(quiet);
  }
  return Object.keys(out).length > 0 ? out : undefined;
}

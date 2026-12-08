/** Format bot reply timing. Prefer seconds when first-word timing is present. */

export function formatReplyLatency(
  latencyMs: number | null | undefined,
  firstWordMs?: number | null,
): string | null {
  if (latencyMs == null || latencyMs < 0) return null;
  if (firstWordMs != null && firstWordMs >= 0) {
    return `first word ${formatSeconds(firstWordMs)} · full reply ${formatSeconds(latencyMs)}`;
  }
  return `${latencyMs}ms`;
}

function formatSeconds(ms: number): string {
  const s = ms / 1000;
  if (s < 10) return `${s.toFixed(1)} s`;
  return `${Math.round(s)} s`;
}

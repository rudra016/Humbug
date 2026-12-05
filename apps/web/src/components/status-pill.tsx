const STATUS_LABEL: Record<string, string> = {
  pending: "Pending",
  queued: "Queued",
  running: "Running",
  done: "Done",
  failed: "Failed",
  cancelled: "Cancelled",
  scoring: "Scoring",
};

export function StatusPill({ status }: { status: string }) {
  const tone =
    status === "done"
      ? "text-pass"
      : status === "failed"
        ? "text-fail"
        : status === "running" || status === "scoring"
          ? "text-warn"
          : "text-ink-2";
  return (
    <span className={`rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${tone}`}>
      {STATUS_LABEL[status] ?? status}
    </span>
  );
}

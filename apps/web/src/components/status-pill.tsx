import { Check, CircleDashed, LoaderCircle, OctagonX, Pause } from "lucide-react";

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

  const Icon =
    status === "done"
      ? Check
      : status === "failed"
        ? OctagonX
        : status === "running" || status === "scoring"
          ? LoaderCircle
          : status === "cancelled"
            ? Pause
            : CircleDashed;

  return (
    <span
      className={`inline-flex items-center gap-1 rounded-control bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${tone}`}
    >
      <Icon
        className={`size-3 shrink-0 ${status === "running" || status === "scoring" ? "animate-spin" : ""}`}
        aria-hidden
      />
      {STATUS_LABEL[status] ?? status}
    </span>
  );
}

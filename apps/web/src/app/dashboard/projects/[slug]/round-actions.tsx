"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { Ban, RotateCcw } from "lucide-react";
import { cancelRound, retryRun } from "./actions";

export function CancelRoundButton({ slug, roundId }: { slug: string; roundId: string }) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  return (
    <div>
      <button
        type="button"
        disabled={pending}
        onClick={() => {
          startTransition(async () => {
            const res = await cancelRound(slug, roundId);
            if (!res.ok) {
              setError(res.error);
              return;
            }
            setError(null);
            router.refresh();
          });
        }}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
      >
        <Ban className="size-3.5" aria-hidden />
        {pending ? "Cancelling…" : "Cancel round"}
      </button>
      {error ? (
        <p className="mt-2 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

export function RetryRunButton({ slug, runId }: { slug: string; runId: string }) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  return (
    <div>
      <button
        type="button"
        disabled={pending}
        onClick={() => {
          startTransition(async () => {
            const res = await retryRun(slug, runId);
            if (!res.ok) {
              setError(res.error);
              return;
            }
            setError(null);
            router.refresh();
          });
        }}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-2.5 py-1 text-[12px] text-ink hover:bg-paper-sunk disabled:opacity-60"
      >
        <RotateCcw className="size-3" aria-hidden />
        {pending ? "Retrying…" : "Retry"}
      </button>
      {error ? (
        <p className="mt-1 text-[12px] text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

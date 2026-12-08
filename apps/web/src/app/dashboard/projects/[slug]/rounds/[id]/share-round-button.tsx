"use client";

import { useState, useTransition } from "react";
import { Check, Link2, Link2Off } from "lucide-react";
import type { RoundShare } from "@/lib/round-types";
import { shareRound, unshareRound } from "../../actions";

export function ShareRoundButton({
  slug,
  roundId,
  initial,
}: {
  slug: string;
  roundId: string;
  initial: RoundShare | null;
}) {
  const [share, setShare] = useState<RoundShare | null>(initial);
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function absoluteUrl(path: string): string {
    if (typeof window === "undefined") return path;
    return `${window.location.origin}${path}`;
  }

  function copy(url: string) {
    void navigator.clipboard.writeText(url).then(
      () => {
        setCopied(true);
        window.setTimeout(() => setCopied(false), 2000);
      },
      () => setError("Couldn’t copy the link."),
    );
  }

  function onShare() {
    setError(null);
    startTransition(async () => {
      const res = await shareRound(slug, roundId);
      if (!res.ok) {
        setError(res.error);
        return;
      }
      setShare(res.share);
      copy(absoluteUrl(res.share.path));
    });
  }

  function onStop() {
    setError(null);
    startTransition(async () => {
      const res = await unshareRound(slug, roundId);
      if (!res.ok) {
        setError(res.error);
        return;
      }
      setShare(null);
      setCopied(false);
    });
  }

  if (share) {
    const url = absoluteUrl(share.path);
    return (
      <div className="flex max-w-md flex-col items-end gap-1.5">
        <div className="flex flex-wrap items-center justify-end gap-2">
          <button
            type="button"
            onClick={() => copy(url)}
            disabled={pending}
            className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
          >
            {copied ? (
              <Check className="size-3.5 text-pass" aria-hidden />
            ) : (
              <Link2 className="size-3.5" aria-hidden />
            )}
            {copied ? "Copied" : "Copy link"}
          </button>
          <button
            type="button"
            onClick={onStop}
            disabled={pending}
            className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
          >
            <Link2Off className="size-3.5" aria-hidden />
            {pending ? "Stopping…" : "Stop sharing"}
          </button>
        </div>
        <p className="max-w-full truncate font-mono text-[11px] text-ink-3" title={url}>
          {url}
        </p>
        {error ? (
          <p className="text-[12px] text-fail" role="alert">
            {error}
          </p>
        ) : null}
      </div>
    );
  }

  return (
    <div className="flex flex-col items-end gap-1.5">
      <button
        type="button"
        onClick={onShare}
        disabled={pending}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-paper px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk disabled:opacity-60"
      >
        <Link2 className="size-3.5" aria-hidden />
        {pending ? "Sharing…" : "Share"}
      </button>
      {error ? (
        <p className="text-[12px] text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

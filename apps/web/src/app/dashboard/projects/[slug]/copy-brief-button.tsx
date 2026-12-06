"use client";

import { useState, useTransition } from "react";
import { Check, Copy } from "lucide-react";
import { fetchFixBrief } from "./actions";

/** Copies the markdown fix brief (project-wide, or for one round). */
export function CopyBriefButton({
  slug,
  roundId,
  className,
}: {
  slug: string;
  /** When set, only open issues that round found. */
  roundId?: string;
  className?: string;
}) {
  const [pending, startTransition] = useTransition();
  const [copied, setCopied] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function copy() {
    if (pending) return;
    setError(null);
    setCopied(false);
    startTransition(async () => {
      const res = await fetchFixBrief(slug, roundId);
      if (!res.ok) {
        setError(res.error);
        return;
      }
      try {
        await navigator.clipboard.writeText(res.markdown);
        setCopied(true);
        window.setTimeout(() => setCopied(false), 2000);
      } catch {
        setError("Couldn’t copy to the clipboard.");
      }
    });
  }

  return (
    <div className={className}>
      <button
        type="button"
        onClick={copy}
        disabled={pending}
        className="inline-flex items-center gap-1.5 rounded-control border border-line bg-card px-3 py-1.5 text-sm font-medium text-ink shadow-hairline hover:bg-paper-sunk disabled:opacity-60"
      >
        {copied ? (
          <Check className="size-3.5 text-pass" aria-hidden />
        ) : (
          <Copy className="size-3.5 text-ink-2" aria-hidden />
        )}
        {pending ? "Copying…" : copied ? "Copied" : "Copy for your agent"}
      </button>
      {error ? (
        <p className="mt-1.5 text-sm text-fail" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

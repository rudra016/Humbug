"use client";

import { useState } from "react";
import { Check, Copy } from "lucide-react";

export function CopySkillText({
  text,
  label = "Copy",
}: {
  text: string;
  label?: string;
}) {
  const [copied, setCopied] = useState(false);

  function onCopy() {
    void navigator.clipboard.writeText(text).then(() => {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    });
  }

  return (
    <button
      type="button"
      onClick={onCopy}
      className="inline-flex items-center gap-1.5 rounded-control border border-line bg-card px-3 py-1.5 text-[13px] text-ink hover:bg-paper-sunk"
    >
      {copied ? (
        <Check className="size-3.5 text-pass" aria-hidden />
      ) : (
        <Copy className="size-3.5" aria-hidden />
      )}
      {copied ? "Copied" : label}
    </button>
  );
}

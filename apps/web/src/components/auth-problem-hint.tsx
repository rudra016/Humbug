"use client";

import { isAuthSetupProblem, requestEditBotAuth } from "@/lib/edit-bot-auth";

/** When a check or API error is about sign-in / missing secrets, offer Edit bot. */
export function AuthProblemHint({
  message,
  className = "mt-2",
}: {
  message: string | null | undefined;
  className?: string;
}) {
  if (!isAuthSetupProblem(message)) return null;
  return (
    <p className={`${className} text-sm text-ink-2`}>
      <button
        type="button"
        onClick={requestEditBotAuth}
        className="font-medium text-ink underline-offset-2 hover:text-accent hover:underline"
      >
        Open Authentication in Edit bot
      </button>
    </p>
  );
}

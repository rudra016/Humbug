/** Opens Edit bot focused on Authentication (hb-112). */

export const EDIT_BOT_AUTH_EVENT = "humbug:edit-bot-auth";

export function requestEditBotAuth(): void {
  if (typeof window === "undefined") return;
  window.dispatchEvent(new Event(EDIT_BOT_AUTH_EVENT));
}

/** True when a check/API message should send the user to Edit bot → Authentication. */
export function isAuthSetupProblem(message: string | null | undefined): boolean {
  if (!message) return false;
  const m = message.toLowerCase();
  return (
    m.includes("sign-in") ||
    m.includes("authentication in edit bot") ||
    m.includes("no secret for") ||
    m.includes("bot's secrets") ||
    m.includes("couldn't log in") ||
    m.includes("turned humbug away after logging in") ||
    m.includes("add it under the bot")
  );
}

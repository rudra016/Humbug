import type { PersonaReport, Round, RunSummary } from "@/lib/round-types";
import type { Turn } from "@/lib/run-types";

export type RoundTurnEvent = {
  run_id: string;
  index: number;
  turn: Turn;
};

export type RoundEventHandlers = {
  onRound: (round: Round) => void;
  onRun: (run: RunSummary) => void;
  onTurn: (ev: RoundTurnEvent) => void;
  onScore?: (report: PersonaReport) => void;
  onEnd: (round: Round) => void;
  onError?: (message: string) => void;
};

/**
 * Fetch-stream SSE for GET /v1/projects/{slug}/rounds/{id}/events.
 * EventSource can't send Authorization; this can.
 */
export async function streamRoundEvents(
  url: string,
  token: string,
  signal: AbortSignal,
  handlers: RoundEventHandlers,
): Promise<"end" | "abort" | "error"> {
  let res: Response;
  try {
    res = await fetch(url, {
      headers: {
        Authorization: `Bearer ${token}`,
        Accept: "text/event-stream",
      },
      signal,
      cache: "no-store",
    });
  } catch (err) {
    if (signal.aborted) return "abort";
    handlers.onError?.(err instanceof Error ? err.message : "Stream failed");
    return "error";
  }

  if (!res.ok || !res.body) {
    handlers.onError?.(
      res.status === 404
        ? "Live updates aren’t available yet."
        : `Stream error (${res.status})`,
    );
    return "error";
  }

  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";
  let eventName = "message";
  let dataLines: string[] = [];

  const flush = () => {
    if (dataLines.length === 0) {
      eventName = "message";
      return;
    }
    const raw = dataLines.join("\n");
    dataLines = [];
    const name = eventName;
    eventName = "message";
    let data: unknown;
    try {
      data = JSON.parse(raw);
    } catch {
      return;
    }
    switch (name) {
      case "round":
        handlers.onRound(data as Round);
        break;
      case "run":
        handlers.onRun(data as RunSummary);
        break;
      case "turn":
        handlers.onTurn(data as RoundTurnEvent);
        break;
      case "score":
        handlers.onScore?.(data as PersonaReport);
        break;
      case "end":
        handlers.onEnd(data as Round);
        break;
      default:
        break;
    }
  };

  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const parts = buffer.split("\n");
      buffer = parts.pop() ?? "";
      for (const line of parts) {
        if (line === "") {
          flush();
          continue;
        }
        if (line.startsWith(":")) continue; // comment / ping
        if (line.startsWith("event:")) {
          eventName = line.slice(6).trim();
          continue;
        }
        if (line.startsWith("data:")) {
          dataLines.push(line.slice(5).trimStart());
        }
      }
    }
    flush();
  } catch (err) {
    if (signal.aborted) return "abort";
    handlers.onError?.(err instanceof Error ? err.message : "Stream dropped");
    return "error";
  }

  return signal.aborted ? "abort" : "end";
}

export function isTerminalRoundStatus(status: string): boolean {
  return status === "done" || status === "failed" || status === "cancelled";
}

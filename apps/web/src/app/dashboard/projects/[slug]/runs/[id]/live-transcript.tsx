"use client";

import { useAuth } from "@clerk/nextjs";
import { useEffect, useRef, useState } from "react";
import { TranscriptViewer } from "@/components/transcript-viewer";
import {
  isTerminalRoundStatus,
  streamRoundEvents,
} from "@/lib/round-events";
import type { RunView, Turn } from "@/lib/run-types";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export function LiveTranscript({
  slug,
  roundId,
  initial,
}: {
  slug: string;
  roundId: string;
  initial: RunView;
}) {
  const { getToken } = useAuth();
  const [view, setView] = useState(initial);
  const finishedRef = useRef(
    isTerminalRoundStatus(initial.run.status) ||
      initial.run.status === "done" ||
      initial.run.status === "failed" ||
      initial.run.status === "cancelled",
  );
  const runId = initial.run.id;

  useEffect(() => {
    if (finishedRef.current) return;

    const ac = new AbortController();
    let cancelled = false;

    async function loop() {
      while (!cancelled && !finishedRef.current) {
        const token = await getToken();
        if (!token || cancelled) return;

        const result = await streamRoundEvents(
          `${API_URL}/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(roundId)}/events`,
          token,
          ac.signal,
          {
            onRound: (round) => {
              if (isTerminalRoundStatus(round.status)) {
                finishedRef.current = true;
              }
            },
            onRun: (run) => {
              if (run.id !== runId) return;
              setView((v) => ({
                ...v,
                run: {
                  ...v.run,
                  status: run.status as typeof v.run.status,
                  input_tokens: run.input_tokens,
                  output_tokens: run.output_tokens,
                  error: run.error,
                  started_at: run.started_at,
                  finished_at: run.finished_at,
                },
              }));
              if (
                run.status === "done" ||
                run.status === "failed" ||
                run.status === "cancelled"
              ) {
                finishedRef.current = true;
              }
            },
            onTurn: (ev) => {
              if (ev.run_id !== runId) return;
              setView((v) => {
                const transcript = v.run.transcript.slice();
                // Place turn at index; fill gaps if needed.
                while (transcript.length < ev.index) {
                  transcript.push({
                    role: "bot",
                    text: "",
                    at: ev.turn.at,
                  } as Turn);
                }
                if (transcript.length === ev.index) {
                  transcript.push(ev.turn);
                } else {
                  transcript[ev.index] = ev.turn;
                }
                return {
                  ...v,
                  run: { ...v.run, transcript },
                };
              });
            },
            onEnd: () => {
              finishedRef.current = true;
            },
          },
        );

        if (cancelled || finishedRef.current || result === "abort") return;
        // Dropped: refetch the run, then reconnect.
        try {
          const token2 = await getToken();
          if (!token2 || cancelled) return;
          const res = await fetch(
            `${API_URL}/v1/projects/${encodeURIComponent(slug)}/runs/${encodeURIComponent(runId)}`,
            {
              headers: { Authorization: `Bearer ${token2}` },
              cache: "no-store",
              signal: ac.signal,
            },
          );
          if (res.ok) {
            const body = (await res.json()) as RunView;
            setView({
              ...body,
              run: {
                ...body.run,
                transcript: Array.isArray(body.run.transcript)
                  ? body.run.transcript
                  : [],
                error: body.run.error ?? null,
              },
              scores: Array.isArray(body.scores) ? body.scores : [],
            });
            if (
              body.run.status === "done" ||
              body.run.status === "failed" ||
              body.run.status === "cancelled"
            ) {
              finishedRef.current = true;
              return;
            }
          }
        } catch {
          /* ignore */
        }
        await new Promise((r) => setTimeout(r, 1000));
      }
    }

    void loop();
    return () => {
      cancelled = true;
      ac.abort();
    };
  }, [getToken, roundId, runId, slug]);

  return <TranscriptViewer view={view} projectSlug={slug} />;
}

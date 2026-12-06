"use client";

import { useRouter } from "next/navigation";
import { useMemo, useState, useTransition } from "react";
import { PersonaFace, type PersonaId } from "@humbug/faces";
import { RefreshCw } from "lucide-react";
import type { Issue, IssuePersona } from "@/lib/issue-types";
import { startRecheck } from "../../actions";

/**
 * Starts a recheck of this round: personas that hit open (non–test-artifact)
 * issues, plus a baseline the API picks. Costs model tokens.
 */
export function RecheckButton({
  slug,
  roundId,
  issues,
  canWrite,
  roundStatus,
}: {
  slug: string;
  roundId: string;
  issues: Issue[];
  canWrite: boolean;
  roundStatus: string;
}) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  const personas = useMemo(() => recheckPersonas(issues), [issues]);

  if (!canWrite || roundStatus !== "done" || personas.length === 0) {
    return null;
  }

  function confirm() {
    if (pending) return;
    setError(null);
    startTransition(async () => {
      const res = await startRecheck(slug, roundId, {
        persona_ids: personas.map((p) => p.id),
      });
      if (!res.ok) {
        setError(res.fields?.persona_ids || res.fields?.recheck_of || res.error);
        return;
      }
      router.push(
        `/dashboard/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(res.round.id)}`,
      );
    });
  }

  return (
    <div>
      {!open ? (
        <button
          type="button"
          onClick={() => {
            setOpen(true);
            setError(null);
          }}
          className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover"
        >
          <RefreshCw className="size-3.5" aria-hidden />
          Recheck
        </button>
      ) : (
        <div className="max-w-md rounded-card border border-line bg-card p-4 shadow-hairline">
          <p className="text-[15px] font-medium text-ink">Start a recheck?</p>
          <p className="mt-1.5 text-sm text-ink-2">
            Reruns the personas below with the same briefs and models, plus a
            baseline that already passed. Uses caller and validator tokens.
          </p>
          <ul className="mt-3 space-y-1.5" aria-label="Personas to recheck">
            {personas.map((p) => (
              <li
                key={p.id}
                className="flex items-center gap-2 text-sm text-ink-2"
              >
                <span className="flex size-7 shrink-0 items-center justify-center overflow-hidden rounded-[4px] bg-[#f4efe4]">
                  <span className="origin-center scale-[0.7]">
                    <PersonaFace
                      persona={p.face as PersonaId}
                      size={40}
                      aria-label={p.name}
                    />
                  </span>
                </span>
                {p.name}
              </li>
            ))}
          </ul>
          <p className="mt-2 text-[13px] text-ink-3">
            Plus a baseline persona if one qualifies.
          </p>
          <div className="mt-4 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={confirm}
              disabled={pending}
              className="inline-flex items-center gap-1.5 rounded-control bg-accent px-3.5 py-2 text-sm font-medium text-accent-ink hover:bg-accent-hover disabled:opacity-60"
            >
              <RefreshCw
                className={`size-3.5 ${pending ? "animate-spin" : ""}`}
                aria-hidden
              />
              {pending ? "Starting…" : "Start recheck"}
            </button>
            <button
              type="button"
              onClick={() => setOpen(false)}
              disabled={pending}
              className="rounded-control px-3 py-2 text-sm text-ink-2 hover:bg-paper-sunk hover:text-ink disabled:opacity-60"
            >
              Cancel
            </button>
          </div>
          {error ? (
            <p className="mt-2 text-sm text-fail" role="alert">
              {error}
            </p>
          ) : null}
        </div>
      )}
    </div>
  );
}

/** Open non–test-artifact issues’ personas (API default set for a recheck). */
function recheckPersonas(issues: Issue[]): IssuePersona[] {
  const byId = new Map<string, IssuePersona>();
  for (const issue of issues) {
    if (issue.in_round !== "found") continue;
    if (issue.status !== "open") continue;
    if (issue.cause === "test_artifact") continue;
    for (const p of issue.personas) {
      byId.set(p.id, p);
    }
  }
  return [...byId.values()];
}

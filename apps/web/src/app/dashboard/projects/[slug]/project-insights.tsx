"use client";

import { useMemo, useRef, useState } from "react";
import { isActiveAnalysis, type Analysis } from "@/lib/analysis-types";
import type { Persona } from "@/lib/persona-types";
import { listProjectPersonas } from "./actions";
import { BotAnalysisSection } from "./bot-analysis";
import { PersonasSection } from "./personas-section";
import { NextStep, Panel, useShell } from "./project-shell";

/**
 * Steps 2 and 3: the bot analysis and the personas written from it. They share
 * state because a finished analysis writes the personas.
 */
export function ProjectInsights({
  slug,
  initialAnalysis,
  initialPersonas,
  canWrite,
  personasLoadError,
}: {
  slug: string;
  initialAnalysis: Analysis | null;
  initialPersonas: Persona[];
  canWrite: boolean;
  personasLoadError?: string;
}) {
  const { progress, updateProgress } = useShell();
  const [analysis, setAnalysis] = useState(initialAnalysis);
  const [personas, setPersonas] = useState(initialPersonas);
  const personasCount = useRef(initialPersonas.length);
  const [generating, setGenerating] = useState(
    () => isActiveAnalysis(initialAnalysis?.status) && initialPersonas.length === 0,
  );

  function updatePersonas(next: Persona[]) {
    personasCount.current = next.length;
    setPersonas(next);
    updateProgress({ personas: next.filter((p) => p.enabled).length });
  }

  function updateGenerating(next: boolean) {
    setGenerating(next);
    updateProgress({ generating: next });
  }

  // Why the analysis recommended each kind of persona, shown in the persona detail.
  const whyByArchetype = useMemo(() => {
    const map: Record<string, string> = {};
    for (const a of analysis?.profile?.archetypes ?? []) {
      if (a.archetype && a.why) map[a.archetype] = a.why;
    }
    return map;
  }, [analysis]);

  const done = progress.analysis === "done";
  const count = progress.personas;

  return (
    <>
      <Panel id="analysis">
        <BotAnalysisSection
          slug={slug}
          initial={initialAnalysis}
          canWrite={canWrite}
          onAnalysisChange={async (next) => {
            const status = next?.status ?? null;
            setAnalysis(next);
            updateProgress({ analysis: status });
            updateGenerating(isActiveAnalysis(status) && personasCount.current === 0);

            if (status === "done" || status === "failed") {
              const res = await listProjectPersonas(slug);
              if (res.ok) {
                updatePersonas(res.personas);
                updateGenerating(false);
              }
            }
          }}
        />
        {done ? (
          <NextStep to="personas">
            {count === 0
              ? "Next: add personas"
              : `Next: see the ${count === 1 ? "persona" : `${count} personas`}`}
          </NextStep>
        ) : null}
      </Panel>

      <Panel id="personas">
        <PersonasSection
          key={personas.map((p) => `${p.id}:${p.current_version}`).join(",") || "empty"}
          slug={slug}
          initial={personas}
          canWrite={canWrite}
          loadError={personasLoadError}
          generating={generating}
          onPersonasChange={updatePersonas}
          whyByArchetype={whyByArchetype}
        />
        {count > 0 && canWrite ? (
          <NextStep to="rounds" intent="new-round">
            Next: start a round
          </NextStep>
        ) : null}
      </Panel>
    </>
  );
}

"use client";

import { useRef, useState } from "react";
import {
  isActiveAnalysis,
  type Analysis,
} from "@/lib/analysis-types";
import type { Persona } from "@/lib/persona-types";
import { listProjectPersonas } from "./actions";
import { BotAnalysisSection } from "./bot-analysis";
import { PersonasSection } from "./personas-section";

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
  const [personas, setPersonas] = useState(initialPersonas);
  const personasCount = useRef(initialPersonas.length);
  const [generating, setGenerating] = useState(
    () =>
      isActiveAnalysis(initialAnalysis?.status) && initialPersonas.length === 0,
  );

  function updatePersonas(next: Persona[]) {
    personasCount.current = next.length;
    setPersonas(next);
  }

  return (
    <>
      <BotAnalysisSection
        slug={slug}
        initial={initialAnalysis}
        canWrite={canWrite}
        onAnalysisChange={async (analysis) => {
          const status = analysis?.status ?? null;
          const active = isActiveAnalysis(status);
          setGenerating(active && personasCount.current === 0);

          if (status === "done" || status === "failed") {
            const res = await listProjectPersonas(slug);
            if (res.ok) {
              updatePersonas(res.personas);
              setGenerating(false);
            }
          }
        }}
      />
      <div className="mt-10">
        <PersonasSection
          key={
            personas.map((p) => `${p.id}:${p.current_version}`).join(",") || "empty"
          }
          slug={slug}
          initial={personas}
          canWrite={canWrite}
          loadError={personasLoadError}
          generating={generating}
          onPersonasChange={updatePersonas}
        />
      </div>
    </>
  );
}

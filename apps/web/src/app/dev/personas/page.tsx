"use client";

import { PersonaReviewGrid } from "@/components/persona-review";
import { PERSONA_FIXTURES } from "@/lib/fixtures/personas";

export default function DevPersonasPage() {
  return (
    <main className="mx-auto max-w-[960px] px-5 py-8 pb-14">
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">
        Dev · persona review
      </p>
      <h1 className="mt-2 font-display text-4xl font-semibold tracking-tight">
        Review the set
      </h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        Fixture personas for the review step. Enable or disable, tweak a brief locally.
        Regenerating waits on the API.
      </p>

      <div className="mt-10">
        <PersonaReviewGrid initial={PERSONA_FIXTURES} />
      </div>
    </main>
  );
}

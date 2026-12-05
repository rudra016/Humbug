"use client";

import {
  PersonaFace,
  PERSONA_IDS,
  getPersona,
  type FaceSize,
} from "@humbug/faces";

const SIZES: FaceSize[] = [156, 72, 40];

export default function DevFacesPage() {
  return (
    <main className="mx-auto max-w-[1180px] px-5 py-8 pb-14">
      <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">
        Dev · persona faces
      </p>
      <h1 className="mt-2 font-display text-4xl font-semibold tracking-tight">
        Four faces, three sizes
      </h1>
      <p className="mt-3 max-w-[66ch] text-ink-2">
        Port of the locked prototype. Hover, tab to, or tap a face: eyes react, mouth
        changes, lines re-draw. At 40 px fine strokes and the second pass are dropped.
      </p>

      <section className="mt-10 grid gap-4 sm:grid-cols-2 lg:grid-cols-4" aria-label="Persona faces">
        {PERSONA_IDS.map((id, i) => {
          const p = getPersona(id);
          return (
            <article
              key={id}
              className="flex flex-col items-stretch gap-3 rounded-card border border-line bg-card p-3.5 shadow-hairline"
            >
              <div className="rounded-[14px] bg-[#f4efe4] px-2.5 py-3">
                <div className="flex justify-center">
                  <PersonaFace persona={id} size={156} delay={i * 0.6} />
                </div>
                <div className="mt-3 flex items-end justify-center gap-7 border-t border-dashed border-line pt-3">
                  {SIZES.slice(1).map((size) => (
                    <PersonaFace key={size} persona={id} size={size} delay={i * 0.6} />
                  ))}
                </div>
              </div>
              <div className="px-1.5 text-center">
                <p className="font-display text-lg font-semibold leading-snug">{p.name}</p>
                <p className="mt-1 text-[13px] leading-snug text-ink-2 text-balance">{p.desc}</p>
              </div>
            </article>
          );
        })}
      </section>
    </main>
  );
}

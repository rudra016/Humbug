import type { PersonaId } from "@humbug/faces";

/** Matches docs/api.md Persona / Persona.version. */
export type PersonaVersion = {
  version: number;
  brief: string;
  /** Validators only; never shown to the caller model. */
  expected: string;
  traits: Record<string, unknown>;
  unknown_terms: string[];
  source: "generated" | "edited";
  created_at: string;
};

export type Persona = {
  id: string;
  archetype: string;
  name: string;
  face: PersonaId;
  enabled: boolean;
  current_version: number;
  version: PersonaVersion;
};

export type PersonaList = { personas: Persona[] };

/** Coerce API JSON into a Persona (null slices, numeric face). */
export function normalizePersona(raw: Persona): Persona {
  const face = raw.face as Persona["face"];
  return {
    ...raw,
    face,
    version: {
      ...raw.version,
      expected: raw.version.expected ?? "",
      traits: raw.version.traits && typeof raw.version.traits === "object" ? raw.version.traits : {},
      unknown_terms: Array.isArray(raw.version.unknown_terms) ? raw.version.unknown_terms : [],
    },
  };
}

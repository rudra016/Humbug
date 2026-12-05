import type { PersonaId } from "@humbug/faces";

/** Matches personas + persona_versions tables (API later). */
export type PersonaVersion = {
  brief: string;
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

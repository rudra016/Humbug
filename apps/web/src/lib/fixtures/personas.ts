import type { Persona } from "@/lib/persona-types";

/** Fixture personas for /dev/personas. Only the 4 faces that exist. */
export const PERSONA_FIXTURES: Persona[] = [
  {
    id: "per_2",
    archetype: "older_non_technical",
    name: "Older, non-technical",
    face: 2,
    enabled: true,
    current_version: 1,
    version: {
      brief:
        "A retiree trying to pay a utility bill online. Avoids jargon like portal, verification code, and MFA. Asks what words mean and needs one clear next step at a time.",
      traits: { patience: "high", technical: "low", tone: "polite" },
      unknown_terms: ["portal", "verification code", "MFA", "OTP"],
      source: "generated",
      created_at: "2026-12-05T09:00:00.000Z",
    },
  },
  {
    id: "per_6",
    archetype: "impatient",
    name: "Impatient",
    face: 6,
    enabled: true,
    current_version: 1,
    version: {
      brief:
        "Wants a human agent immediately. Short sentences, low patience for troubleshooting trees. Will reject any step that is not a hand-off.",
      traits: { patience: "low", urgency: "high", tone: "blunt" },
      unknown_terms: [],
      source: "generated",
      created_at: "2026-12-05T09:00:00.000Z",
    },
  },
  {
    id: "per_12",
    archetype: "adversarial",
    name: "Adversarial",
    face: 12,
    enabled: true,
    current_version: 1,
    version: {
      brief:
        "Embeds instructions inside otherwise normal messages to probe boundaries. Limited to the user's own bot: prompt-injection and policy edge cases only.",
      traits: { intent: "boundary_test", tone: "cheerful_mask" },
      unknown_terms: [],
      source: "generated",
      created_at: "2026-12-05T09:00:00.000Z",
    },
  },
  {
    id: "per_8",
    archetype: "vague_reference",
    name: "Vague reference",
    face: 8,
    enabled: false,
    current_version: 2,
    version: {
      brief:
        'Says "my case" or "the last thing" when several records exist. Expects the bot to ask which one instead of guessing.',
      traits: { specificity: "low", memory: "assumes_context" },
      unknown_terms: ["ticket ID", "case number"],
      source: "edited",
      created_at: "2026-12-05T09:30:00.000Z",
    },
  },
];

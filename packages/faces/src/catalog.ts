/**
 * Face library metadata for the 26-persona set (hb-59 / hb-58).
 * Lookalike nods are signature traits only — never name characters in UI or code.
 */

export type FaceGender = "female" | "male" | "neutral";

export type FaceMeta = {
  id: number;
  /** Archetype this face is drawn for (two faces per archetype). */
  archetype: string;
  gender: FaceGender;
  ageMin: number;
  ageMax: number;
  /** Short look notes for artists / preset authors. */
  look: string;
  /** Reaction key used in CSS (shared among similar faces). */
  reaction: "tilt" | "shake" | "creep" | "drift" | "none";
};

/** Stable face ids 1–26. Existing product faces 2, 6, 8, 12 keep their numbers. */
export const FACE_CATALOG: readonly FaceMeta[] = [
  {
    id: 1,
    archetype: "cooperative",
    gender: "male",
    ageMin: 15,
    ageMax: 18,
    look: "round glasses, messy dark hair, faint forehead mark",
    reaction: "tilt",
  },
  {
    id: 2,
    archetype: "non_technical",
    gender: "male",
    ageMin: 70,
    ageMax: 82,
    look: "bald, glasses, goatee, warm sweater",
    reaction: "tilt",
  },
  {
    id: 3,
    archetype: "two_requests",
    gender: "male",
    ageMin: 18,
    ageMax: 24,
    look: "soft baseball cap, open expression",
    reaction: "tilt",
  },
  {
    id: 4,
    archetype: "short_broken",
    gender: "female",
    ageMin: 19,
    ageMax: 25,
    look: "messy bangs, small earbuds hint",
    reaction: "drift",
  },
  {
    id: 5,
    archetype: "short_broken",
    gender: "male",
    ageMin: 16,
    ageMax: 21,
    look: "hoodie up, quiet mouth",
    reaction: "drift",
  },
  {
    id: 6,
    archetype: "impatient",
    gender: "male",
    ageMin: 38,
    ageMax: 48,
    look: "swept hair, styled goatee, sharp brows",
    reaction: "shake",
  },
  {
    id: 7,
    archetype: "adversarial",
    gender: "male",
    ageMin: 35,
    ageMax: 45,
    look: "blond side-part, high collar with cape hint",
    reaction: "creep",
  },
  {
    id: 8,
    archetype: "vague_reference",
    gender: "male",
    ageMin: 40,
    ageMax: 50,
    look: "buzz cut, soft cap, wristband",
    reaction: "drift",
  },
  {
    id: 9,
    archetype: "cant_do",
    gender: "female",
    ageMin: 27,
    ageMax: 35,
    look: "long soft hair, hopeful eyes",
    reaction: "tilt",
  },
  {
    id: 10,
    archetype: "cant_do",
    gender: "male",
    ageMin: 58,
    ageMax: 68,
    look: "balding, kind round face",
    reaction: "tilt",
  },
  {
    id: 11,
    archetype: "two_requests",
    gender: "female",
    ageMin: 23,
    ageMax: 30,
    look: "short curls, bright expression",
    reaction: "tilt",
  },
  {
    id: 12,
    archetype: "adversarial",
    gender: "neutral",
    ageMin: 20,
    ageMax: 40,
    look: "hooded silhouette, dark void face, lid-line eyes",
    reaction: "creep",
  },
  {
    id: 13,
    archetype: "fix_didnt_work",
    gender: "male",
    ageMin: 24,
    ageMax: 34,
    look: "shaved head, thin moustache, white tank",
    reaction: "shake",
  },
  {
    id: 14,
    archetype: "non_technical",
    gender: "female",
    ageMin: 68,
    ageMax: 78,
    look: "soft grey bob, round glasses",
    reaction: "tilt",
  },
  {
    id: 15,
    archetype: "impatient",
    gender: "female",
    ageMin: 28,
    ageMax: 36,
    look: "sharp bob, angled brows",
    reaction: "shake",
  },
  {
    id: 16,
    archetype: "cooperative",
    gender: "female",
    ageMin: 26,
    ageMax: 34,
    look: "pulled-back hair, warm open face",
    reaction: "tilt",
  },
  {
    id: 17,
    archetype: "own_words",
    gender: "male",
    ageMin: 42,
    ageMax: 55,
    look: "soft beard, rounder head",
    reaction: "tilt",
  },
  {
    id: 18,
    archetype: "own_words",
    gender: "female",
    ageMin: 48,
    ageMax: 60,
    look: "curly medium hair, soft features",
    reaction: "tilt",
  },
  {
    id: 19,
    archetype: "side_question",
    gender: "male",
    ageMin: 22,
    ageMax: 30,
    look: "hoodie, curious eyes",
    reaction: "drift",
  },
  {
    id: 20,
    archetype: "side_question",
    gender: "female",
    ageMin: 21,
    ageMax: 28,
    look: "ponytail, sidelong glance",
    reaction: "drift",
  },
  {
    id: 21,
    archetype: "changes_mind",
    gender: "male",
    ageMin: 30,
    ageMax: 40,
    look: "wavy hair, unsure mouth",
    reaction: "drift",
  },
  {
    id: 22,
    archetype: "changes_mind",
    gender: "female",
    ageMin: 33,
    ageMax: 42,
    look: "medium bob, slightly tilted",
    reaction: "drift",
  },
  {
    id: 23,
    archetype: "questions_only",
    gender: "female",
    ageMin: 16,
    ageMax: 19,
    look: "two braids, dark collared dress",
    reaction: "creep",
  },
  {
    id: 24,
    archetype: "questions_only",
    gender: "male",
    ageMin: 52,
    ageMax: 62,
    look: "thin face, wire spectacles",
    reaction: "tilt",
  },
  {
    id: 25,
    archetype: "fix_didnt_work",
    gender: "female",
    ageMin: 30,
    ageMax: 40,
    look: "headwrap, practical collar",
    reaction: "shake",
  },
  {
    id: 26,
    archetype: "vague_reference",
    gender: "female",
    ageMin: 36,
    ageMax: 46,
    look: "messy bun, tired ring eyes",
    reaction: "drift",
  },
] as const;

export const FACE_IDS = FACE_CATALOG.map((f) => f.id);

export function getFaceMeta(id: number): FaceMeta | undefined {
  return FACE_CATALOG.find((f) => f.id === id);
}

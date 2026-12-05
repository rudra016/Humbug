/**
 * Face library metadata: 26 faces, two per archetype (hb-58, hb-59).
 * Each face has a gender and age range, so a persona's name, age and
 * pronouns fit it. Lookalike nods are signature traits only: no character
 * is named anywhere in the product or the code.
 */

export type FaceGender = "female" | "male" | "neutral";

export type FaceMeta = {
  id: number;
  /** Archetype this face is drawn for (two faces per archetype). */
  archetype: string;
  gender: FaceGender;
  ageMin: number;
  ageMax: number;
  /** Short look notes. */
  look: string;
  /** Reaction key used in CSS (shared among similar faces). */
  reaction: "tilt" | "shake" | "creep" | "drift" | "none";
  /** A subtle lookalike nod (signature traits only). */
  nod?: boolean;
};

const f = (
  id: number,
  archetype: string,
  gender: FaceGender,
  ageMin: number,
  ageMax: number,
  look: string,
  reaction: FaceMeta["reaction"],
  nod = false,
): FaceMeta => ({ id, archetype, gender, ageMin, ageMax, look, reaction, ...(nod ? { nod } : {}) });

/** Stable face ids 1-26. The first faces, 2, 6, 8 and 12, keep their numbers. */
export const FACE_CATALOG: readonly FaceMeta[] = [
  f(1, "cooperative", "male", 15, 18, "round glasses, messy dark hair, small forehead scar, maroon sweater", "tilt", true),
  f(2, "non_technical", "male", 70, 82, "bald, glasses, goatee, khaki sweater", "tilt", true),
  f(3, "two_requests", "male", 38, 48, "swept-back dark hair, sculpted goatee, smirk, a glow on the chest", "tilt", true),
  f(4, "short_broken", "female", 19, 25, "long hair with messy bangs, earbuds", "drift"),
  f(5, "short_broken", "male", 16, 21, "hoodie up, quiet mouth", "drift"),
  f(6, "impatient", "male", 38, 48, "spiky hair, square jaw, narrowed eyes", "shake"),
  f(7, "adversarial", "male", 35, 45, "neat blond side part, square jaw, navy suit with a red cape", "creep", true),
  f(8, "vague_reference", "male", 40, 50, "soft brown hair, worried brows", "drift"),
  f(9, "cant_do", "female", 27, 35, "long straight hair, centre part", "tilt"),
  f(10, "cant_do", "male", 40, 48, "buzz cut, broad jaw, big grin, bright tee", "tilt", true),
  f(11, "two_requests", "female", 23, 30, "shoulder-length curls", "tilt"),
  f(12, "adversarial", "neutral", 20, 40, "hooded silhouette, dark void face, lid-line eyes", "creep"),
  f(13, "fix_didnt_work", "male", 24, 34, "shaved head, thin moustache, white tank", "shake", true),
  f(14, "non_technical", "female", 68, 78, "short grey curls, glasses, cardigan", "tilt"),
  f(15, "impatient", "female", 28, 36, "sharp black bob with a fringe, angled brows", "shake"),
  f(16, "cooperative", "female", 26, 34, "hair up in a bun, warm open face", "tilt"),
  f(17, "own_words", "male", 42, 55, "short hair, full soft beard", "tilt"),
  f(18, "own_words", "female", 48, 60, "shoulder-length wavy hair going grey", "tilt"),
  f(19, "side_question", "male", 22, 30, "short sides, floppy fringe, hoodie", "tilt"),
  f(20, "side_question", "female", 21, 28, "high ponytail, sidelong glance", "tilt"),
  f(21, "changes_mind", "male", 30, 40, "wavy hair over the ears, stubble", "drift"),
  f(22, "changes_mind", "female", 33, 42, "chin-length bob with a side part", "drift"),
  f(23, "questions_only", "female", 16, 19, "two long braids, blunt fringe, dark dress with a white collar", "none", true),
  f(24, "questions_only", "male", 52, 62, "thin face, receding grey hair, wire glasses", "tilt"),
  f(25, "fix_didnt_work", "female", 30, 40, "headwrap, frustrated brows", "shake"),
  f(26, "vague_reference", "female", 36, 46, "messy bun, tired eyes", "drift"),
];

export const FACE_IDS = FACE_CATALOG.map((m) => m.id);

export function getFaceMeta(id: number): FaceMeta | undefined {
  return FACE_CATALOG.find((m) => m.id === id);
}

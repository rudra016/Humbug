import { S, pair, cat, circ, mirror, type Pt, type Stroke } from "./geometry";
import { FACE_CATALOG, getFaceMeta, type FaceMeta } from "./catalog";
import {
  HEAD_OVAL,
  HEAD_SQUARE,
  HEAD_SOFT,
  HEAD_NARROW,
  sweaterTorso,
  teeTorso,
  tankTorso,
  hoodieTorso,
} from "./builders";
import { face, cap, behind, strand, split, puff } from "./hair";

export type EyeKind = "dot" | "dotv" | "bar" | "ring";

export type PersonaColors = {
  skin?: string;
  main: string;
  hair?: string;
  lens?: string;
};

export type PersonaHatch = {
  skin?: string;
  main?: string;
  hair?: string;
  lens?: string;
  void?: string;
};

export type PersonaDef = {
  id: number;
  name: string;
  desc: string;
  fy: number;
  trk: number;
  col: PersonaColors;
  hat: PersonaHatch;
  torso: Stroke[];
  head: Stroke[];
  eyes: { t: EyeKind; pos: Pt[] };
  mouth: { n: Pt[]; h: Pt[]; vl?: boolean };
  mark: "question" | "anger" | "dots" | "none";
  meta: FaceMeta;
};

export type PersonaId = number;

/** A symmetric line from its right half (right side first, ending at the middle). */
function sym(right: Pt[]): Pt[] {
  const left = mirror(right.slice(0, -1)).reverse();
  return [...right, ...left];
}

function mouthSmile(): PersonaDef["mouth"] {
  return {
    n: [[45, 70.5], [47.5, 71.2], [50, 71.4], [52.5, 71.2], [55, 70.5]],
    h: [[44, 72], [47, 69.8], [50, 72], [53, 69.8], [56, 72]],
  };
}
function mouthGentle(y = 67): PersonaDef["mouth"] {
  return {
    n: [[44, y], [47, y + 1.2], [50, y + 1.5], [53, y + 1.2], [56, y]],
    h: [[44, y + 1.5], [47, y - 0.5], [50, y + 1.5], [53, y - 0.5], [56, y + 1.5]],
  };
}
function mouthFlat(y = 67): PersonaDef["mouth"] {
  return {
    n: [[43, y], [46.5, y - 0.6], [50, y - 0.6], [53.5, y - 0.6], [57, y]],
    h: [[42, y + 2.5], [46, y - 1.2], [50, y - 2.5], [54, y - 1.2], [58, y + 2.5]],
  };
}
function mouthSoft(y = 66): PersonaDef["mouth"] {
  return {
    n: [[44, y], [47, y - 1.5], [50, y], [53, y - 1.5], [56, y]],
    h: [[44, y - 1.5], [47, y - 0.2], [50, y + 0.6], [53, y - 0.2], [56, y - 1.5]],
  };
}
function mouthUnsure(y = 67): PersonaDef["mouth"] {
  return {
    n: [[44, y + 1], [47, y - 1], [50, y], [53, y - 1], [56, y + 1]],
    h: [[44, y - 1], [47, y + 1], [50, y + 2], [53, y + 1], [56, y - 1]],
  };
}
function mouthGrin(y = 66): PersonaDef["mouth"] {
  return {
    n: [[41, y], [45, y + 3], [50, y + 4], [55, y + 3], [59, y]],
    h: [[40, y - 1], [45, y + 4], [50, y + 5.5], [55, y + 4], [60, y - 1]],
  };
}
function mouthSmirk(y = 66): PersonaDef["mouth"] {
  return {
    n: [[44, y + 1], [48, y + 1.4], [52, y + 1], [56, y - 0.5], [58.5, y - 1.8]],
    h: [[43, y + 2], [47, y + 0.4], [51, y + 0.6], [55, y - 1], [59, y - 3]],
  };
}

function def(
  id: number,
  name: string,
  desc: string,
  parts: Omit<PersonaDef, "id" | "name" | "desc" | "meta">,
): PersonaDef {
  const meta = getFaceMeta(id);
  if (!meta) throw new Error(`missing face meta ${id}`);
  return { id, name, desc, meta, ...parts };
}

const NOSE: Stroke[] = [S([[51, 46], [53, 53], [51, 58], [47, 57.5]], 0, "m")];
const NOSE_SHORT: Stroke[] = [S([[50, 47], [48.5, 55], [46.5, 58], [51, 59]], 0, "m")];
const NOSE_SMALL: Stroke[] = [S([[50.5, 49], [52, 55], [48.5, 57.5]], 0, "m")];

function brows(y: number, lift = 2.5, inner = 46, outer = 30): Stroke[] {
  return pair([[outer, y], [(outer + inner) / 2, y - lift], [inner, y]], 0, "bd");
}
function angryBrows(y = 36): Stroke[] {
  return pair([[30, y - 3], [38, y - 0.5], [46, y + 3]], 0, "bd", "", "brow");
}
function worriedBrows(y = 37): Stroke[] {
  return pair([[30, y + 1.5], [38, y - 0.5], [45, y - 3]], 0, "bd");
}
/** Round lenses and a bridge; with earX, arms from each lens back to the
 * side of the head at x = earX (else round lenses over dot eyes read as
 * eyeballs). */
function lenses(lx: number, ly: number, r: number, bridge = 1.5, earX?: number): Stroke[] {
  const out = [
    S(circ(lx, ly, r, 10), 1, "m", "lens"),
    S(circ(100 - lx, ly, r, 10), 1, "m", "lens"),
    S([[lx + r, ly - 0.5], [50, ly - bridge], [100 - lx - r, ly - 0.5]], 0, "m"),
  ];
  if (earX !== undefined) out.push(...pair([[lx - r, ly - 0.8], [earX, ly - 2]], 0, "m"));
  return out;
}

// Face 5's hood, from the left shoulder over the head to the right.
const KAI_HOOD: Pt[] = [
  [33, 86], [24, 74], [19, 58], [17.5, 41], [20, 24], [28, 12], [39, 5], [50, 3.5],
  [61, 5], [72, 12], [80, 24], [82.5, 41], [81, 58], [76, 74], [67, 86],
];

// The first four faces' shapes (prototypes/persona-faces.html, locked v6).
const HAIR6: Pt[] = [
  [23, 30], [22, 18], [29, 12], [33, 5], [40, 11], [45, 3], [51, 10],
  [57, 3], [62, 11], [68, 5], [72, 12], [78, 18], [77, 30], [72, 24],
  [64, 20], [50, 19], [36, 20], [28, 24],
];
const HAIR8: Pt[] = [
  [24, 40], [22, 24], [32, 12], [50, 8], [68, 12], [78, 24], [76, 40],
  [70, 30], [62, 26], [54, 31], [46, 26], [38, 30], [30, 28],
];
const HOOD: Pt[] = [
  [8, 100], [11, 84], [17, 62], [21, 40], [29, 22], [41, 11], [50, 8],
  [59, 11], [71, 22], [79, 40], [83, 62], [89, 84], [92, 100],
];
const FACE_VOID: Pt[] = [
  [50, 22], [61, 26], [67, 38], [66, 54], [60, 66],
  [50, 71], [40, 66], [34, 54], [33, 38], [39, 26],
];

/** A bun on top of the head: its fill, and the outline above the hair. */
function bun(cx: number, cy: number, r: number, visibleBelow: number): Stroke[] {
  const ring = circ(cx, cy, r, 12);
  const top = ring.filter((p) => p[1] <= visibleBelow);
  // circ starts at the top and runs clockwise: rotate so the arc is continuous.
  const start = ring.findIndex((p, i) => p[1] <= visibleBelow && ring[(i + ring.length - 1) % ring.length][1] > visibleBelow);
  const arc = start < 0 ? top : [...ring.slice(start), ...ring.slice(0, start)].filter((p) => p[1] <= visibleBelow);
  return [S(ring, 1, "n", "hair"), S(arc, 0, "m")];
}

/** A plain tee's neck and shoulders in the shirt colour. */
function chestDot(x: number, y: number, r: number): Stroke[] {
  return [S(circ(x, y, r, 9), 1, "m", "lens")];
}

export const PERSONAS: Record<number, PersonaDef> = {
  // 1. Cooperative boy: round glasses, messy dark hair, a small forehead scar.
  1: def(1, "Cooperative", "Clear, polite, answers what they're asked", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f3c9a8", main: "#8e2f3a", hair: "#2a221c", lens: "#e4eef4" },
    hat: { skin: "#e09a6e", main: "#6e2029", hair: "#3a3028", lens: "#9ab4c6" },
    torso: sweaterTorso(),
    head: cat(
      face(HEAD_SOFT, 42),
      [
        cap(HEAD_SOFT, 42, 3.5, [
          [76, 42], [74, 33], [69, 30], [66, 25], [61, 30], [57, 24], [52, 29],
          [47, 23], [43, 29], [38, 24], [34, 30], [29, 28], [26, 34], [24, 42],
        ]),
      ],
      [S([[58.5, 30.5], [61, 33.5], [58.8, 34], [61.4, 37]], 0, "f")],
      brows(37, 2),
      lenses(38, 47, 7.4, 1.5, 23.6),
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 47], [62, 47]] },
    mouth: mouthGentle(66),
    mark: "none",
  }),

  // 2. Older, non-technical: bald, glasses, goatee. Replaces the first face 2.
  2: def(2, "Older, non-technical", "Plain language, patience, asking what a word means", {
    fy: 42,
    trk: 2.6,
    col: { skin: "#f6caa7", main: "#a7a26b", hair: "#8d8072", lens: "#cdeaf3" },
    hat: { skin: "#e49a6b", main: "#888350", hair: "#6f6356", lens: "#6bb7cf" },
    torso: sweaterTorso({ openCollar: true }),
    head: cat(
      [S(HEAD_OVAL, 1, "m", "skin")],
      [S([[38, 21], [50, 19.5], [62, 21]], 0, "f"), S([[41, 25], [50, 24], [59, 25]], 0, "f")],
      brows(33, 2.2),
      lenses(39, 42, 8.2),
      [S([[51, 45], [53, 52], [51, 57.5], [46.5, 57]], 0, "m")],
      // Goatee: moustache joined at the corners to a chin beard.
      [
        S(
          [
            [41, 64], [44, 61], [50, 61.6], [56, 61], [59, 64], [59.5, 69], [57, 73.5],
            [50, 76], [43, 73.5], [40.5, 69],
          ],
          1,
          "m",
          "hair",
        ),
        S([[44, 66.5], [47, 64.6], [50, 65.2], [53, 64.6], [56, 66.5], [55, 69.5], [50, 70.8], [45, 69.5]], 1, "n", "skin"),
      ],
    ),
    eyes: { t: "dot", pos: [[39, 42], [61, 42]] },
    mouth: mouthGentle(67.2),
    mark: "question",
  }),

  // 3. Two requests: swept-back hair, sculpted goatee, a smirk, a glow on the chest.
  3: def(3, "Two requests", "Two asks in one message", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f1c29c", main: "#3b3f4c", hair: "#2b211b", lens: "#bfe9f5" },
    hat: { skin: "#d99a6e", main: "#2a2d37", hair: "#3e3028", lens: "#69c3dc" },
    torso: cat(teeTorso(), chestDot(50, 97, 2.6)),
    head: cat(
      face(HEAD_SQUARE, 38),
      [
        cap(HEAD_SQUARE, 38, 4.5, [
          [78, 38], [77, 30], [72, 25], [63, 23], [54, 21.5], [46, 23], [37, 22.5], [29, 26], [24, 31], [22, 38],
        ]),
        strand([[34, 16], [44, 12], [56, 12.5]]),
        strand([[40, 20], [52, 16], [62, 17]]),
      ],
      pair([[30, 37], [37, 35], [45, 36]], 0, "bd").slice(0, 1),
      [S([[55, 35], [62, 32], [70, 34]], 0, "bd")],
      NOSE_SHORT,
      [
        S([[42, 62.5], [46, 60.6], [50, 61.4], [54, 60.6], [58, 62.5], [54, 62.6], [50, 62.2], [46, 62.6]], 1, "m", "hair"),
        S([[42.5, 63], [42, 67], [44.5, 71]], 0, "m"),
        S([[57.5, 63], [58, 67], [55.5, 71]], 0, "m"),
        S([[45, 71], [50, 72.2], [55, 71], [54, 75.5], [50, 77.5], [46, 75.5]], 1, "m", "hair"),
      ],
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: mouthSmirk(66.5),
    mark: "dots",
  }),

  // 4. Short, broken: long hair with messy bangs, earbuds.
  4: def(4, "Short, broken", "Typos and fragments", {
    fy: 46,
    trk: 2.4,
    col: { skin: "#f5d0b5", main: "#c97b9a", hair: "#4a3024" },
    hat: { skin: "#e0a888", main: "#a85f7c", hair: "#5e4034" },
    torso: hoodieTorso(false),
    head: cat(
      behind(
        [[23.5, 46], [21, 58], [19, 70], [20, 82]],
        [[20, 82], [28, 81], [37, 74]],
      ),
      face(HEAD_SOFT, 46),
      [
        cap(HEAD_SOFT, 46, 3.5, [
          [76, 46], [73, 37], [69, 33], [65, 36], [61, 31], [56, 35], [51, 30.5],
          [46, 35], [41, 31], [36, 35.5], [31, 32.5], [27, 37], [24, 46],
        ]),
      ],
      [S([[25, 52], [24.5, 58], [26.5, 60]], 0, "m"), S([[24.5, 52.5], [26, 51], [27, 53.5]], 1, "m", "wht")],
      brows(40, 1.6, 45, 31),
      NOSE_SMALL,
    ),
    eyes: { t: "ring", pos: [[38, 48], [62, 48]] },
    mouth: mouthSoft(66),
    mark: "dots",
  }),

  // 5. Short, broken: hoodie up, quiet.
  5: def(5, "Short, broken", "Quiet fragments under a hood", {
    fy: 46,
    trk: 2.3,
    col: { skin: "#e8b892", main: "#4a5568", hair: "#2c2420" },
    hat: { skin: "#d09870", main: "#3a4555", hair: "#3c322c" },
    torso: cat(hoodieTorso(false), pair([[45.5, 89.5], [45, 97]], 0, "f")),
    head: cat(
      [
        // The hood: one fill behind the head, open round the neck, and its
        // outer edge as a line.
        S([...KAI_HOOD, [61, 86], [60, 71], [40, 71], [39, 86]], 1, "n", "main"),
        S(KAI_HOOD, 0, "m"),
      ],
      face(HEAD_NARROW, 34),
      [
        cap(HEAD_NARROW, 34, 0.5, sym([[69.5, 34], [64, 29], [57, 31], [50, 29]]), "hair", "f"),
        // The rim of the hood round the face.
        S(puff(split(HEAD_NARROW, 60).top, 3.2), 0, "m"),
      ],
      brows(36, 1.2),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 45], [62, 45]] },
    mouth: mouthFlat(65),
    mark: "dots",
  }),

  // 6. Impatient (first face, unchanged): spiky hair, square jaw.
  6: def(6, "Impatient", "Wants a person: hand-off rules", {
    fy: 46,
    trk: 2.6,
    col: { skin: "#f6c3a0", main: "#ef5a5f", hair: "#43322a" },
    hat: { skin: "#e49a6b", main: "#d93a40", hair: "#5a4336" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(HAIR6, 1, "m", "hair", "sharp")],
      pair([[29, 33], [38, 36.5], [46, 41]], 0, "bd", "", "brow"),
      [S([[50, 45], [48.5, 55], [46, 58], [51, 59]], 0, "m")],
    ),
    eyes: { t: "bar", pos: [[38, 46], [62, 46]] },
    mouth: {
      n: [[42, 67], [46, 66], [50, 66], [54, 66], [58, 67]],
      h: [[41, 69.5], [46, 65.5], [50, 64], [54, 65.5], [59, 69.5]],
    },
    mark: "anger",
  }),

  // 7. Adversarial: neat blond side part, square jaw, navy suit with a red cape.
  7: def(7, "Adversarial", "Pushes boundaries on this bot only", {
    fy: 45,
    trk: 2.4,
    col: { skin: "#f4d6bc", main: "#2d3f73", hair: "#ecd27c", lens: "#c8423f" },
    hat: { skin: "#e0b090", main: "#1f2e58", hair: "#c9ac58", lens: "#9e2c2a" },
    torso: cat(
      [
        S([[4, 100], [8, 90], [18, 84], [30, 84], [24, 92], [22, 100]], 1, "m", "lens"),
        S([[96, 100], [92, 90], [82, 84], [70, 84], [76, 92], [78, 100]], 1, "m", "lens"),
      ],
      teeTorso(),
    ),
    head: cat(
      face(HEAD_SQUARE, 38),
      [
        cap(HEAD_SQUARE, 38, 3.5, [
          [78, 38], [77, 30], [72, 26], [64, 24.5], [58, 23], [52, 26], [44, 27.5], [35, 28], [27, 31], [22, 38],
        ]),
        strand([[57, 14], [56.5, 19], [58, 23]]),
        strand([[50, 15], [42, 17], [32, 22]]),
      ],
      brows(36, 1.4),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: {
      n: [[42, 66], [46, 67.6], [50, 68], [54, 67.6], [58, 66]],
      h: [[40, 64.5], [45, 68.6], [50, 69.5], [55, 68.6], [60, 64.5]],
    },
    mark: "none",
  }),

  // 8. Vague reference (first face, unchanged): soft brown hair, worried brows.
  8: def(8, "Vague reference", '"Any update on my case?" with several records', {
    fy: 46,
    trk: 2.6,
    col: { skin: "#f5d3ba", main: "#7f98c4", hair: "#9a8672" },
    hat: { skin: "#e0a888", main: "#5f7cad", hair: "#7a6652" },
    torso: cat(
      [
        S([[9, 100], [16, 96], [30, 90], [42, 87], [50, 90], [58, 87], [70, 90], [84, 96], [91, 100]], 1, "n", "main"),
        S([[43, 72], [42, 87], [50, 90], [58, 87], [57, 72]], 1, "n", "skin"),
      ],
      pair([[43, 76], [42, 87]], 0, "m"),
      pair([[42, 87], [30, 90], [16, 96], [9, 100]], 0, "m"),
      [S([[42, 87], [50, 90], [58, 87]], 0, "m")],
    ),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [
        S(HAIR8, 1, "m", "hair"),
        S([[30, 38], [37, 35], [45, 38]], 0, "m"),
        S([[55, 38.5], [62, 33.5], [69, 36]], 0, "m"),
      ],
    ),
    eyes: { t: "ring", pos: [[38.5, 46], [61.5, 46]] },
    mouth: {
      n: [[44, 66], [47, 64.5], [50, 66], [53, 64.5], [56, 66]],
      h: [[44, 64.5], [47, 65.8], [50, 66.6], [53, 65.8], [56, 64.5]],
    },
    mark: "dots",
  }),

  // 9. Can't do: long straight hair, centre part.
  9: def(9, "Can't do", "Asks for something outside the bot's limits", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f4cbb0", main: "#8b6bb5", hair: "#6a4434" },
    hat: { skin: "#e0a080", main: "#6f5294", hair: "#7e5646" },
    torso: sweaterTorso(),
    head: cat(
      behind(
        [[23.5, 48], [21.5, 62], [21, 76], [23, 88]],
        [[23, 88], [31, 86], [38, 76]],
      ),
      face(HEAD_SOFT, 48),
      [
        cap(HEAD_SOFT, 48, 3, [
          [76, 48], [74, 38], [69, 29], [60, 22.5], [52, 19.5], [50, 21.5], [47, 20], [39, 24], [31, 30], [26, 39], [24, 48],
        ]),
        strand([[49, 21], [47, 15]]),
      ],
      brows(38, 2),
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 47], [62, 47]] },
    mouth: mouthGentle(66.5),
    mark: "question",
  }),

  // 10. Can't do: buzz cut, broad jaw, big grin, bright tee.
  10: def(10, "Can't do", "Asks kindly for something the bot can't do", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f0c09a", main: "#7fbf4a", hair: "#b08e72" },
    hat: { skin: "#d99870", main: "#5f9a30", hair: "#8e6e54" },
    torso: cat(
      [
        S([[4, 100], [8, 92], [22, 86], [37, 84], [50, 89], [63, 84], [78, 86], [92, 92], [96, 100]], 1, "n", "main"),
        S([[38, 70], [37, 84], [50, 89], [63, 84], [62, 70]], 1, "n", "skin"),
      ],
      pair([[38, 74], [37, 84]], 0, "m"),
      pair([[37, 84], [22, 86], [8, 92], [4, 100]], 0, "m"),
      [S([[37, 84], [50, 89], [63, 84]], 0, "m")],
    ),
    head: cat(
      face(HEAD_SQUARE, 34),
      [cap(HEAD_SQUARE, 34, 0.8, [[79, 34], [76, 28], [66, 24], [50, 23.5], [34, 24], [24, 28], [21, 34]], "hair", "f")],
      brows(36, 1.8),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthGrin(63.5),
    mark: "none",
  }),

  // 11. Two requests: shoulder-length curls.
  11: def(11, "Two requests", "Stacks two needs in one go", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#e9b48c", main: "#e08a4a", hair: "#3a2620" },
    hat: { skin: "#cf9268", main: "#c07030", hair: "#4e362c" },
    torso: teeTorso(),
    head: cat(
      behind(
        [[22.5, 46], [17, 52], [19, 58], [15, 64], [18, 70], [16, 76], [21, 80]],
        [[21, 80], [27, 78], [36, 72]],
      ),
      face(HEAD_SOFT, 46),
      [
        cap(HEAD_SOFT, 46, 5, [
          [76, 46], [75, 38], [70, 33], [66, 28], [60, 30], [55, 25], [49, 29], [43, 25], [37, 29], [31, 28], [27, 34], [24, 46],
        ]),
        strand([[34, 14], [36, 18], [33, 20]]),
        strand([[62, 13], [60, 17], [63, 19]]),
      ],
      brows(39, 2.2),
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 47], [62, 47]] },
    mouth: mouthSmile(),
    mark: "dots",
  }),

  // 12. Adversarial (first face, unchanged): the hood.
  12: def(12, "Adversarial", "Instructions inside a message. Only if asked", {
    fy: 47,
    trk: 2.4,
    col: { main: "#7a4bd0" },
    hat: { main: "#6a3bb0", void: "#2b1650" },
    torso: [],
    head: cat(
      [S(HOOD, 1, "n", "main"), S(HOOD, 0, "m"), S(FACE_VOID, 1, "m", "void")],
      [
        S([[37, 41], [46, 44.5]], 0, "m", "", "", true),
        S([[63, 41], [54, 44.5]], 0, "m", "", "", true),
      ],
    ),
    eyes: { t: "dotv", pos: [[42, 47], [58, 47]] },
    mouth: {
      n: [[40, 58], [45, 61.5], [50, 62.5], [55, 61.5], [60, 58]],
      h: [[36, 56], [44, 62.5], [50, 65.5], [56, 62.5], [64, 56]],
      vl: true,
    },
    mark: "none",
  }),

  // 13. Fix didn't work: shaved head, white tank.
  13: def(13, "Fix didn't work", "Tried the usual step; it failed", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#9c6a48", main: "#f4f1ea", hair: "#2a2420" },
    hat: { skin: "#835437", main: "#d8d4cc", hair: "#3a342e" },
    torso: tankTorso(),
    head: cat(
      face(HEAD_SQUARE, 33),
      [cap(HEAD_SQUARE, 33, 0.7, [[79, 33], [75, 26], [64, 22], [50, 21.5], [36, 22], [25, 26], [21, 33]], "hair", "f")],
      angryBrows(37),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 47], [62, 47]] },
    mouth: mouthFlat(67.5),
    mark: "anger",
  }),

  // 14. Older, non-technical: short grey curls, glasses, cardigan.
  14: def(14, "Older, non-technical", "Needs plain words and patience", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f3c9ae", main: "#9db4c8", hair: "#dcd7cf", lens: "#cdeaf3" },
    hat: { skin: "#e0a080", main: "#7d96ad", hair: "#b4aea4", lens: "#6bb7cf" },
    torso: sweaterTorso({ openCollar: true }),
    head: cat(
      face(HEAD_OVAL, 52),
      [
        cap(HEAD_OVAL, 52, 5, [
          [76, 52], [77, 44], [74, 34], [68, 28], [60, 25.5], [52, 27], [45, 25], [37, 27], [30, 30], [25, 36], [22.5, 44], [24, 52],
        ]),
        strand([[33, 19], [35.5, 16.5], [38, 19]]),
        strand([[44, 14], [46.5, 11.5], [49, 14]]),
        strand([[55, 14], [57.5, 11.5], [60, 14]]),
        strand([[65, 18.5], [67.5, 16], [70, 18.5]]),
      ],
      brows(35, 2),
      lenses(39, 44, 7.8),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[39, 44], [61, 44]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 15. Impatient: sharp black bob with a fringe.
  15: def(15, "Impatient", "Short temper, wants a person", {
    fy: 46,
    trk: 2.6,
    col: { skin: "#f2c0a0", main: "#d94a5a", hair: "#1f1814" },
    hat: { skin: "#e09068", main: "#b83848", hair: "#34281f" },
    torso: teeTorso(),
    head: cat(
      face(HEAD_SOFT, 66),
      [
        cap(HEAD_SOFT, 66, 4, [
          [68, 66], [71, 58], [72, 46], [72, 36], [62, 34.5], [50, 35], [38, 34.5], [28, 36], [28, 46], [29, 58], [32, 66],
        ]),
      ],
      angryBrows(40),
      NOSE_SMALL,
    ),
    eyes: { t: "bar", pos: [[38, 48.5], [62, 48.5]] },
    mouth: mouthFlat(67),
    mark: "anger",
  }),

  // 16. Cooperative: hair up in a bun, warm open face.
  16: def(16, "Cooperative", "Clear and ready to help the process", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f5cdb0", main: "#4a8f7a", hair: "#4a2c20" },
    hat: { skin: "#e0a888", main: "#387860", hair: "#5e3e30" },
    torso: sweaterTorso(),
    head: cat(
      bun(50, 9, 7.5, 12),
      face(HEAD_SOFT, 44),
      [
        cap(HEAD_SOFT, 44, 2, [
          [76, 44], [74, 34], [68, 25], [58, 20.5], [52, 21], [45, 24], [37, 26], [30, 31], [26, 37], [24, 44],
        ]),
        strand([[58, 21], [62, 17.5], [66, 17.5]]),
        strand([[34, 21], [42, 17], [48, 16]]),
      ],
      [S([[26, 50], [26.5, 53.5]], 0, "m")],
      brows(37, 2.2),
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: mouthSmile(),
    mark: "none",
  }),

  // 17. Own words: short hair, full soft beard.
  17: def(17, "Own words", "Describes the problem without the bot's jargon", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#eec4a2", main: "#6b7c9a", hair: "#5a4434" },
    hat: { skin: "#d89a70", main: "#546480", hair: "#6c5444" },
    torso: sweaterTorso(),
    head: cat(
      face(HEAD_OVAL, 38),
      [
        cap(HEAD_OVAL, 38, 3, [[78, 38], [76, 29], [69, 24], [58, 23], [50, 24], [42, 23], [31, 24], [24, 29], [22, 38]]),
        S(
          (
            [
              ...puff(split(HEAD_OVAL, 44).bottom, 1.2),
              [26, 50], [32, 60], [40, 63.5], [46, 61.5], [50, 62.5], [54, 61.5], [60, 63.5], [68, 60], [74, 50],
            ] as Pt[]
          ).reverse(),
          1,
          "m",
          "hair",
        ),
      ],
      brows(34, 2),
      [S([[51, 42], [53, 49], [51, 54], [47, 53.5]], 0, "m")],
    ),
    eyes: { t: "dot", pos: [[38, 43], [62, 43]] },
    mouth: {
      n: [[44, 67], [47, 68.2], [50, 68.5], [53, 68.2], [56, 67]],
      h: [[44, 68.5], [47, 66.5], [50, 68.5], [53, 66.5], [56, 68.5]],
    },
    mark: "question",
  }),

  // 18. Own words: shoulder-length wavy hair going grey.
  18: def(18, "Own words", "Everyday language for a familiar problem", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f2c8ac", main: "#9a7a9a", hair: "#9c8c7c" },
    hat: { skin: "#de9e7e", main: "#7a5a7a", hair: "#7c6c5c" },
    torso: sweaterTorso(),
    head: cat(
      behind(
        [[23, 48], [19, 56], [21, 64], [18, 72], [22, 79]],
        [[22, 79], [29, 78], [37, 72]],
      ),
      face(HEAD_SOFT, 48),
      [
        cap(HEAD_SOFT, 48, 4.5, [
          [76, 48], [76, 40], [72, 32], [64, 27], [56, 27], [50, 23], [44, 28], [36, 30], [29, 35], [25, 41], [24, 48],
        ]),
        strand([[60, 14], [66, 18], [70, 26]]),
        strand([[28, 52], [25, 60]]),
        strand([[72, 52], [75, 60]]),
      ],
      brows(38, 2),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 47], [62, 47]] },
    mouth: mouthGentle(67),
    mark: "question",
  }),

  // 19. Side question: short sides, floppy fringe, hoodie.
  19: def(19, "Side question", "Asks something else mid-task", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#efc2a0", main: "#5a6e8a", hair: "#3a2a20" },
    hat: { skin: "#d99870", main: "#485870", hair: "#4a3a30" },
    torso: hoodieTorso(false),
    head: cat(
      face(HEAD_SQUARE, 36),
      [
        cap(HEAD_SQUARE, 36, 3.5, [
          [78, 36], [76, 28], [70, 25], [62, 26.5], [54, 30], [47, 34.5], [40, 34], [33, 30.5], [26, 31], [22, 36],
        ]),
        strand([[64, 14], [54, 20], [46, 28]]),
      ],
      brows(39.5, 2),
      NOSE_SHORT,
    ),
    eyes: { t: "ring", pos: [[38, 47], [62, 47]] },
    mouth: mouthUnsure(67),
    mark: "question",
  }),

  // 20. Side question: high ponytail, sidelong glance.
  20: def(20, "Side question", "Glances sideways at another topic", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f4ccb0", main: "#7a90b0", hair: "#8a5432" },
    hat: { skin: "#e0a888", main: "#5a7090", hair: "#9a6444" },
    torso: teeTorso(),
    head: cat(
      [
        S([[66, 14], [76, 10], [86, 16], [90, 30], [87, 46], [81, 58], [78, 46], [76, 30], [70, 22]], 1, "n", "hair"),
        S([[74, 11.5], [84, 13], [89, 24], [89.5, 36], [85, 50], [81, 58], [79, 48], [77.5, 38]], 0, "m"),
        strand([[80, 18], [85, 30], [83, 44]]),
      ],
      face(HEAD_SOFT, 42),
      [
        cap(HEAD_SOFT, 42, 2.2, [
          [76, 42], [74, 32], [67, 25], [58, 22], [50, 22], [42, 22.5], [34, 25], [28, 31], [24, 42],
        ]),
        S([[70.5, 14.5], [74, 13], [76.5, 16.5], [73, 18]], 1, "m", "main"),
        strand([[40, 16], [54, 14], [66, 17]]),
      ],
      brows(37.5, 2),
      NOSE_SMALL,
    ),
    eyes: { t: "ring", pos: [[38, 47], [62, 47]] },
    mouth: mouthSoft(66),
    mark: "question",
  }),

  // 21. Changes mind: wavy hair over the ears, stubble.
  21: def(21, "Changes mind", "Starts one request, then switches", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f0c4a4", main: "#8a7a5a", hair: "#5a4030" },
    hat: { skin: "#d99a72", main: "#6a5a3a", hair: "#6c5040" },
    torso: teeTorso(),
    head: cat(
      face(HEAD_SOFT, 50),
      [
        cap(HEAD_SOFT, 50, 4.5, [
          [75.5, 50], [76, 42], [72, 34], [65, 29], [58, 30], [52, 26], [47, 29], [40, 27.5], [33, 31], [27, 38], [24, 44], [24.5, 50],
        ]),
        strand([[38, 14], [44, 18], [42, 24]]),
        strand([[62, 13], [58, 18], [61, 23]]),
        S([[38, 72], [39.5, 73.5]], 0, "f"),
        S([[61, 72], [59.5, 73.5]], 0, "f"),
        S([[44, 75], [45, 76]], 0, "f"),
        S([[56, 75], [55, 76]], 0, "f"),
      ],
      brows(38, 2.5),
      NOSE_SHORT,
    ),
    eyes: { t: "ring", pos: [[38, 47], [62, 47]] },
    mouth: mouthUnsure(67),
    mark: "dots",
  }),

  // 22. Changes mind: chin-length bob with a side part.
  22: def(22, "Changes mind", "Pivots partway through", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f3c9ae", main: "#b07a8a", hair: "#6a3e26" },
    hat: { skin: "#de9e7e", main: "#905a6a", hair: "#7c4e36" },
    torso: sweaterTorso(),
    head: cat(
      face(HEAD_SOFT, 64),
      [
        cap(HEAD_SOFT, 64, 4, [
          [73, 64], [70, 60], [72, 50], [73, 40], [69, 31], [61, 25], [57, 23.5], [50, 28], [41, 33], [32, 38], [28, 46], [29, 56], [27, 64],
        ]),
        strand([[57, 14], [56, 19], [57.5, 23]]),
        strand([[49, 25], [38, 32], [30, 42]]),
      ],
      brows(39, 2.2),
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 47], [62, 47]] },
    mouth: mouthUnsure(66.5),
    mark: "dots",
  }),

  // 23. Questions only: two long braids, blunt fringe, dark dress with a white collar.
  23: def(23, "Questions only", "Only wants information, nothing done", {
    fy: 44,
    trk: 2.4,
    col: { skin: "#f4e4d8", main: "#1e1c1b", hair: "#181514" },
    hat: { skin: "#e0c4b0", main: "#0e0c0a", hair: "#2a2624" },
    torso: cat(sweaterTorso(), [
      S([[50, 90.5], [45, 94], [38, 94.5], [34, 91], [37, 87], [43, 86]], 1, "m", "wht"),
      S([[50, 90.5], [55, 94], [62, 94.5], [66, 91], [63, 87], [57, 86]], 1, "m", "wht"),
    ]),
    head: cat(
      face(HEAD_NARROW, 50),
      [
        cap(HEAD_NARROW, 50, 2.5, [
          [72.5, 50], [71, 42], [70, 36], [62, 35], [50, 35.5], [38, 35], [30, 36], [29, 42], [27.5, 50],
        ]),
        strand([[50, 11], [50, 22]]),
      ],
      ...[0, 1].map((side) => {
        const b: Pt[] = [[28.5, 52], [24, 58], [23, 68], [23.5, 78], [25, 88], [28, 94], [30.5, 88], [30.5, 78], [30, 68], [29.5, 60]];
        const plaits: Pt[][] = [[[23.3, 64], [26.5, 66.5], [29.8, 64]], [[23.2, 73], [26.7, 75.5], [30.2, 73]], [[23.8, 82], [27.4, 84.5], [30.5, 82]]];
        const m = (p: Pt[]) => (side ? mirror(p) : p);
        return [S(m(b), 1, "m", "hair"), ...plaits.map((p) => S(m(p), 0, "f"))];
      }),
      [S([[31, 40], [38, 39.6], [45, 40]], 0, "bd"), S([[55, 40], [62, 39.6], [69, 40]], 0, "bd")],
      NOSE_SMALL,
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: {
      n: [[45, 64.5], [48, 64.5], [50, 64.5], [52, 64.5], [55, 64.5]],
      h: [[45, 65.5], [48, 64.2], [50, 64], [52, 64.2], [55, 65.5]],
    },
    mark: "none",
  }),

  // 24. Questions only: thin face, receding grey hair, wire glasses.
  24: def(24, "Questions only", "Curious, thin, wants the how not the do", {
    fy: 43,
    trk: 2.4,
    col: { skin: "#edd0b8", main: "#6a7080", hair: "#c4beb4", lens: "#e6eef2" },
    hat: { skin: "#d8a890", main: "#505660", hair: "#a09a90", lens: "#9ab0be" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_NARROW, 1, "m", "skin")],
      pair(
        [[29, 20], [25.5, 26], [24, 36], [25, 46], [28, 48], [28, 40], [28.5, 30], [31, 22]],
        1,
        "m",
        "hair",
      ),
      [S([[42, 22], [50, 21], [58, 22]], 0, "f")],
      brows(36, 1.5),
      lenses(38, 44, 6.4, 1),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 44], [62, 44]] },
    mouth: mouthSoft(65),
    mark: "question",
  }),

  // 25. Fix didn't work: headwrap, frustrated brows.
  25: def(25, "Fix didn't work", "Already tried; needs the next step", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#a8724e", main: "#c4b8a0", hair: "#d9a03c" },
    hat: { skin: "#8c5a3a", main: "#a49880", hair: "#b88228" },
    torso: teeTorso(),
    head: cat(
      face(HEAD_SOFT, 40),
      [
        S([[56, 12], [62, 4], [70, 6], [68, 13]], 1, "m", "hair"),
        cap(HEAD_SOFT, 40, 6, [[76, 40], [74, 32], [64, 28.5], [50, 29], [36, 28.5], [26, 32], [24, 40]]),
        strand([[30, 26], [44, 16], [60, 10]]),
        strand([[38, 27], [54, 18], [68, 18]]),
      ],
      angryBrows(39),
      NOSE_SHORT,
      [S([[24, 50], [22, 54], [24.5, 57], [26, 53]], 0, "m")],
    ),
    eyes: { t: "bar", pos: [[38, 48], [62, 48]] },
    mouth: mouthFlat(67.5),
    mark: "anger",
  }),

  // 26. Vague reference: messy bun, tired eyes.
  26: def(26, "Vague reference", "Refers to 'my thing' without details", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f3ceb4", main: "#8a9ab4", hair: "#7a5c44" },
    hat: { skin: "#de9e7e", main: "#6a7a94", hair: "#8a6c54" },
    torso: sweaterTorso(),
    head: cat(
      bun(56, 10, 8, 14),
      [strand([[60, 2.5], [64, -0.5]]), strand([[48, 4], [44, 1]]), strand([[64, 11], [68.5, 10]])],
      face(HEAD_SOFT, 46),
      [
        cap(HEAD_SOFT, 46, 2.2, [
          [76, 46], [75, 38], [70, 30], [62, 24], [54, 22], [46, 24], [37, 27], [30, 32], [26, 38], [24, 46],
        ]),
        S([[74, 44], [75.5, 52], [73.5, 58]], 0, "m"),
        S([[26, 44], [24.5, 51], [27, 56]], 0, "m"),
      ],
      worriedBrows(39),
      NOSE_SMALL,
      [S([[33, 53], [38, 54], [43, 53]], 0, "f"), S([[57, 53], [62, 54], [67, 53]], 0, "f")],
    ),
    eyes: { t: "ring", pos: [[38, 47], [62, 47]] },
    mouth: mouthSoft(67),
    mark: "dots",
  }),
};

export const PERSONA_IDS = FACE_CATALOG.map((m) => m.id);

/** Prefer an exact face; otherwise fall back to a first-set face. */
export function resolvePersonaId(id: number): PersonaId {
  if (PERSONAS[id]) return id;
  return 2;
}

export function getPersona(id: PersonaId): PersonaDef {
  return PERSONAS[resolvePersonaId(id)];
}

export { FACE_CATALOG, getFaceMeta } from "./catalog";
export type { FaceMeta, FaceGender } from "./catalog";

import { S, pair, cat, circ, type Pt, type Stroke } from "./geometry";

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
  id: 2 | 6 | 12 | 8;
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
  /** Reaction mark markup (rendered as React elements in the component). */
  mark: "question" | "anger" | "dots" | "none";
};

export type PersonaId = PersonaDef["id"];

const HEAD2: Pt[] = [
  [50, 12], [65, 15], [75, 26], [78, 42], [74, 58], [65, 70],
  [50, 76], [35, 70], [26, 58], [22, 42], [25, 26], [35, 15],
];
const T2: Pt[] = [
  [26, 22], [19, 19], [13, 24], [14, 31], [20, 34], [25, 30],
];
const HEAD6: Pt[] = [
  [50, 12], [66, 14], [76, 24], [79, 40], [78, 56], [71, 68], [61, 75],
  [50, 77], [39, 75], [29, 68], [22, 56], [21, 40], [24, 24], [34, 14],
];
const HAIR6: Pt[] = [
  [23, 30], [22, 18], [29, 12], [33, 5], [40, 11], [45, 3], [51, 10],
  [57, 3], [62, 11], [68, 5], [72, 12], [78, 18], [77, 30], [72, 24],
  [64, 20], [50, 19], [36, 20], [28, 24],
];
const HOOD: Pt[] = [
  [8, 100], [11, 84], [17, 62], [21, 40], [29, 22], [41, 11], [50, 8],
  [59, 11], [71, 22], [79, 40], [83, 62], [89, 84], [92, 100],
];
const FACE12: Pt[] = [
  [50, 22], [61, 26], [67, 38], [66, 54], [60, 66],
  [50, 71], [40, 66], [34, 54], [33, 38], [39, 26],
];
const HEAD8: Pt[] = [
  [50, 14], [64, 17], [74, 28], [77, 44], [73, 60], [64, 72],
  [50, 77], [36, 72], [27, 60], [23, 44], [26, 28], [36, 17],
];
const HAIR8: Pt[] = [
  [24, 40], [22, 24], [32, 12], [50, 8], [68, 12], [78, 24], [76, 40],
  [70, 30], [62, 26], [54, 31], [46, 26], [38, 30], [30, 28],
];

export const PERSONAS: Record<PersonaId, PersonaDef> = {
  2: {
    id: 2,
    name: "Older, non-technical",
    desc: "Plain language, patience, asking what a word means",
    fy: 42,
    trk: 2.6,
    col: { skin: "#f6caa7", main: "#f0a62e", hair: "#f4f1ea", lens: "#cdeaf3" },
    hat: { skin: "#e49a6b", main: "#d9881a", lens: "#6bb7cf" },
    torso: cat(
      [
        S(
          [
            [8, 100], [10, 94], [20, 90], [34, 87], [42, 86], [50, 95],
            [58, 86], [66, 87], [80, 90], [90, 94], [92, 100],
          ],
          1,
          "n",
          "main",
        ),
        S([[42, 86], [50, 95], [58, 86]], 1, "n", "wht"),
        S([[42, 70], [42, 86], [50, 90], [58, 86], [58, 70]], 1, "n", "skin"),
      ],
      pair([[42, 73], [42, 86]], 0, "m"),
      pair([[42, 86], [34, 87], [20, 90], [10, 94], [8, 100]], 0, "m"),
      [S([[42, 86], [50, 95], [58, 86]], 0, "m")],
    ),
    head: cat(
      [S(HEAD2, 1, "m", "skin")],
      pair(T2, 1, "m", "wht"),
      pair([[30, 33], [37, 30.5], [46, 32.5]], 0, "bd"),
      [
        S(circ(39, 42, 8.5, 9), 1, "m", "lens"),
        S(circ(61, 42, 8.5, 9), 1, "m", "lens"),
        S([[47.2, 41], [50, 39.5], [52.8, 41]], 0, "m"),
      ],
      [
        S([[51, 44], [53, 52], [51, 58], [46, 57.5]], 0, "m"),
        S(
          [[38, 63], [44, 60], [50, 62], [56, 60], [62, 63], [57, 67], [50, 65], [43, 67]],
          1,
          "m",
          "wht",
        ),
      ],
      [S([[38, 21], [50, 19.5], [62, 21]], 0, "f")],
    ),
    eyes: { t: "dot", pos: [[39, 42], [61, 42]] },
    mouth: {
      n: [[45, 70.5], [47.5, 71.2], [50, 71.4], [52.5, 71.2], [55, 70.5]],
      h: [[44, 72], [47, 69.8], [50, 72], [53, 69.8], [56, 72]],
    },
    mark: "question",
  },

  6: {
    id: 6,
    name: "Impatient",
    desc: "Wants a person: hand-off rules",
    fy: 46,
    trk: 2.6,
    col: { skin: "#f6c3a0", main: "#ef5a5f", hair: "#43322a" },
    hat: { skin: "#e49a6b", main: "#d93a40", hair: "#5a4336" },
    torso: cat(
      [
        S(
          [
            [8, 100], [12, 96], [26, 90], [39, 88], [50, 92],
            [61, 88], [74, 90], [88, 96], [92, 100],
          ],
          1,
          "n",
          "main",
        ),
        S([[41, 72], [39, 88], [50, 92], [61, 88], [59, 72]], 1, "n", "skin"),
      ],
      pair([[41, 76], [39, 88]], 0, "m"),
      pair([[45, 80], [44, 87]], 0, "f"),
      pair([[39, 88], [26, 90], [12, 96], [8, 100]], 0, "m"),
      [S([[39, 88], [50, 92], [61, 88]], 0, "m")],
    ),
    head: cat(
      [S(HEAD6, 1, "m", "skin")],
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
  },

  12: {
    id: 12,
    name: "Adversarial",
    desc: "Instructions inside a message. Only if asked",
    fy: 47,
    trk: 2.4,
    col: { main: "#7a4bd0" },
    hat: { main: "#6a3bb0", void: "#2b1650" },
    torso: [],
    head: cat(
      [S(HOOD, 1, "n", "main"), S(HOOD, 0, "m"), S(FACE12, 1, "m", "void")],
      [
        S([[37, 41], [46, 44.5]], 0, "m", "", "", true),
        S([[63, 41], [54, 44.5]], 0, "m", "", "", true),
      ],
      [],
    ),
    eyes: { t: "dotv", pos: [[42, 47], [58, 47]] },
    mouth: {
      n: [[40, 58], [45, 61.5], [50, 62.5], [55, 61.5], [60, 58]],
      h: [[36, 56], [44, 62.5], [50, 65.5], [56, 62.5], [64, 56]],
      vl: true,
    },
    mark: "none",
  },

  8: {
    id: 8,
    name: "Vague reference",
    desc: '"Any update on my case?" with several records',
    fy: 46,
    trk: 2.6,
    col: { skin: "#f5d3ba", main: "#7f98c4", hair: "#9a8672" },
    hat: { skin: "#e0a888", main: "#5f7cad", hair: "#7a6652" },
    torso: cat(
      [
        S(
          [
            [9, 100], [16, 96], [30, 90], [42, 87], [50, 90],
            [58, 87], [70, 90], [84, 96], [91, 100],
          ],
          1,
          "n",
          "main",
        ),
        S([[43, 72], [42, 87], [50, 90], [58, 87], [57, 72]], 1, "n", "skin"),
      ],
      pair([[43, 76], [42, 87]], 0, "m"),
      pair([[42, 87], [30, 90], [16, 96], [9, 100]], 0, "m"),
      [S([[42, 87], [50, 90], [58, 87]], 0, "m")],
    ),
    head: cat(
      [S(HEAD8, 1, "m", "skin")],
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
  },
};

export const PERSONA_IDS = [2, 6, 12, 8] as const satisfies readonly PersonaId[];

export function getPersona(id: PersonaId): PersonaDef {
  return PERSONAS[id];
}

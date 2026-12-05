import { S, pair, cat, type Pt, type Stroke } from "./geometry";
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
  collaredDressTorso,
  capeCollarTorso,
  glasses,
  roundGlasses,
  goatee,
  thinMoustache,
  styledGoatee,
  foreheadMark,
  softBrows,
  sharpBrows,
  softCap,
  baseballCap,
  wristband,
} from "./builders";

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

const SPIKY_HAIR: Pt[] = [
  [23, 30], [22, 18], [29, 12], [33, 5], [40, 11], [45, 3], [51, 10],
  [57, 3], [62, 11], [68, 5], [72, 12], [78, 18], [77, 30], [72, 24],
  [64, 20], [50, 19], [36, 20], [28, 24],
];
const SWEPT_HAIR: Pt[] = [
  [24, 36], [22, 22], [30, 12], [42, 8], [55, 10], [68, 14], [78, 24],
  [80, 38], [72, 28], [60, 20], [48, 18], [36, 22], [28, 28],
];
const MESSY_HAIR: Pt[] = [
  [24, 40], [22, 24], [32, 12], [50, 8], [68, 12], [78, 24], [76, 40],
  [70, 30], [62, 26], [54, 31], [46, 26], [38, 30], [30, 28],
];
const BOB_HAIR: Pt[] = [
  [22, 42], [20, 28], [28, 14], [50, 10], [72, 14], [80, 28], [78, 42],
  [72, 36], [50, 32], [28, 36],
];
const CURLY_HAIR: Pt[] = [
  [22, 44], [18, 30], [24, 16], [38, 10], [50, 8], [62, 10], [76, 16],
  [82, 30], [78, 44], [70, 36], [58, 30], [50, 34], [42, 30], [30, 36],
];
const LONG_HAIR: Pt[] = [
  [20, 50], [18, 32], [26, 16], [40, 10], [50, 8], [60, 10], [74, 16],
  [82, 32], [80, 50], [76, 62], [70, 48], [50, 40], [30, 48], [24, 62],
];
const PONYTAIL: Pt[] = [
  [28, 36], [26, 20], [38, 12], [50, 10], [62, 12], [72, 22], [70, 34],
  [62, 28], [50, 26], [38, 28],
];
const PONY_TAIL: Pt[] = [
  [68, 28], [78, 24], [86, 32], [84, 48], [76, 52], [70, 40],
];
const GREY_BOB: Pt[] = [
  [22, 40], [20, 26], [30, 14], [50, 10], [70, 14], [80, 26], [78, 40],
  [70, 34], [50, 30], [30, 34],
];
const BRAIDS_L: Pt[] = [
  [28, 28], [24, 40], [22, 55], [26, 68], [30, 58], [32, 42], [34, 30],
];
const BRAIDS_R: Pt[] = [
  [72, 28], [76, 40], [78, 55], [74, 68], [70, 58], [68, 42], [66, 30],
];
const HOOD: Pt[] = [
  [8, 100], [11, 84], [17, 62], [21, 40], [29, 22], [41, 11], [50, 8],
  [59, 11], [71, 22], [79, 40], [83, 62], [89, 84], [92, 100],
];
const FACE_VOID: Pt[] = [
  [50, 22], [61, 26], [67, 38], [66, 54], [60, 66],
  [50, 71], [40, 66], [34, 54], [33, 38], [39, 26],
];
const HEADWRAP: Pt[] = [
  [20, 40], [24, 18], [40, 10], [50, 8], [60, 10], [76, 18], [80, 40],
  [70, 32], [50, 28], [30, 32],
];
const BLOND_SIDE: Pt[] = [
  [26, 38], [24, 22], [34, 12], [50, 10], [64, 12], [74, 20], [76, 34],
  [68, 26], [55, 20], [42, 22], [32, 28],
];

const EAR_L: Pt[] = [[26, 22], [19, 19], [13, 24], [14, 31], [20, 34], [25, 30]];

function mouthSmile(): PersonaDef["mouth"] {
  return {
    n: [[45, 70.5], [47.5, 71.2], [50, 71.4], [52.5, 71.2], [55, 70.5]],
    h: [[44, 72], [47, 69.8], [50, 72], [53, 69.8], [56, 72]],
  };
}
function mouthFlat(): PersonaDef["mouth"] {
  return {
    n: [[42, 67], [46, 66], [50, 66], [54, 66], [58, 67]],
    h: [[41, 69.5], [46, 65.5], [50, 64], [54, 65.5], [59, 69.5]],
  };
}
function mouthSoft(): PersonaDef["mouth"] {
  return {
    n: [[44, 66], [47, 64.5], [50, 66], [53, 64.5], [56, 66]],
    h: [[44, 64.5], [47, 65.8], [50, 66.6], [53, 65.8], [56, 64.5]],
  };
}
function mouthGrin(): PersonaDef["mouth"] {
  return {
    n: [[40, 58], [45, 61.5], [50, 62.5], [55, 61.5], [60, 58]],
    h: [[36, 56], [44, 62.5], [50, 65.5], [56, 62.5], [64, 56]],
    vl: true,
  };
}
function mouthUnsure(): PersonaDef["mouth"] {
  return {
    n: [[44, 68], [47, 66], [50, 67], [53, 66], [56, 68]],
    h: [[44, 66], [47, 68], [50, 69], [53, 68], [56, 66]],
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

const NOSE = [S([[51, 44], [53, 52], [51, 58], [46, 57.5]], 0, "m")];
const NOSE_SHORT = [S([[50, 45], [48.5, 55], [46, 58], [51, 59]], 0, "m")];

export const PERSONAS: Record<number, PersonaDef> = {
  // 1 — cooperative (lookalike: round glasses, messy hair, forehead mark)
  1: def(1, "Cooperative", "Clear, polite, answers what they're asked", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f3c9a8", main: "#3d6bb3", hair: "#2a221c", lens: "#d8e8f4" },
    hat: { skin: "#e09a6e", main: "#2f568f", hair: "#3a3028", lens: "#7a9eb8" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(MESSY_HAIR, 1, "m", "hair")],
      foreheadMark(),
      softBrows(34),
      roundGlasses(38, 46, 7.4),
      NOSE_SHORT,
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: mouthSmile(),
    mark: "none",
  }),

  // 2 — non_technical (lookalike: bald, glasses, goatee)
  2: def(2, "Older, non-technical", "Plain language, patience, asking what a word means", {
    fy: 42,
    trk: 2.6,
    col: { skin: "#f6caa7", main: "#f0a62e", hair: "#4a4038", lens: "#cdeaf3" },
    hat: { skin: "#e49a6b", main: "#d9881a", hair: "#5a5048", lens: "#6bb7cf" },
    torso: sweaterTorso({ openCollar: true }),
    head: cat(
      [S(HEAD_OVAL, 1, "m", "skin")],
      pair(EAR_L, 1, "m", "wht"),
      softBrows(33),
      glasses(39, 42),
      [
        S([[51, 44], [53, 52], [51, 58], [46, 57.5]], 0, "m"),
        S(
          [[38, 63], [44, 60], [50, 62], [56, 60], [62, 63], [57, 67], [50, 65], [43, 67]],
          1,
          "m",
          "wht",
        ),
      ],
      goatee(),
      [S([[38, 21], [50, 19.5], [62, 21]], 0, "f")],
    ),
    eyes: { t: "dot", pos: [[39, 42], [61, 42]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 3 — two_requests male
  3: def(3, "Two requests", "Two asks in one message", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#efc4a0", main: "#5a8f6a", hair: "#3a2e28" },
    hat: { skin: "#d99a6e", main: "#457554", hair: "#4a3c34" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      baseballCap(),
      softBrows(36),
      NOSE_SHORT,
    ),
    eyes: { t: "dot", pos: [[38, 46], [62, 46]] },
    mouth: mouthSmile(),
    mark: "dots",
  }),

  // 4 — short_broken female
  4: def(4, "Short, broken", "Typos and fragments", {
    fy: 45,
    trk: 2.4,
    col: { skin: "#f5d0b5", main: "#c97b9a", hair: "#5c4034" },
    hat: { skin: "#e0a888", main: "#a85f7c", hair: "#6e4e40" },
    torso: hoodieTorso(false),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [
        S(MESSY_HAIR, 1, "m", "hair"),
        S([[28, 36], [36, 30], [46, 36]], 0, "m"),
        S([[54, 36], [64, 28], [72, 34]], 0, "m"),
      ],
      softBrows(35),
      NOSE,
    ),
    eyes: { t: "ring", pos: [[38, 46], [62, 46]] },
    mouth: mouthSoft(),
    mark: "dots",
  }),

  // 5 — short_broken male
  5: def(5, "Short, broken", "Quiet fragments under a hood", {
    fy: 46,
    trk: 2.3,
    col: { skin: "#e8b892", main: "#4a5568", hair: "#2c2420" },
    hat: { skin: "#d09870", main: "#3a4555", hair: "#3c322c" },
    torso: hoodieTorso(true),
    head: cat(
      [S(HEAD_NARROW, 1, "m", "skin")],
      softBrows(34),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 45], [62, 45]] },
    mouth: mouthFlat(),
    mark: "dots",
  }),

  // 6 — impatient (lookalike: swept hair, styled goatee)
  6: def(6, "Impatient", "Wants a person: hand-off rules", {
    fy: 46,
    trk: 2.6,
    col: { skin: "#f6c3a0", main: "#ef5a5f", hair: "#43322a" },
    hat: { skin: "#e49a6b", main: "#d93a40", hair: "#5a4336" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(SWEPT_HAIR, 1, "m", "hair", "sharp")],
      sharpBrows(),
      styledGoatee(),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 46], [62, 46]] },
    mouth: mouthFlat(),
    mark: "anger",
  }),

  // 7 — adversarial (lookalike: blond side-part, cape collar)
  7: def(7, "Adversarial", "Pushes boundaries on this bot only", {
    fy: 44,
    trk: 2.4,
    col: { skin: "#f2d2b4", main: "#d4c48a", hair: "#e8d48a" },
    hat: { skin: "#e0b090", main: "#b8a86a", hair: "#c4b070" },
    torso: capeCollarTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(BLOND_SIDE, 1, "m", "hair")],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthFlat(),
    mark: "none",
  }),

  // 8 — vague_reference (lookalike: buzz, cap, wristband)
  8: def(8, "Vague reference", '"Any update on my case?" with several records', {
    fy: 46,
    trk: 2.6,
    col: { skin: "#f5d3ba", main: "#7f98c4", hair: "#3a342e" },
    hat: { skin: "#e0a888", main: "#5f7cad", hair: "#4a443c" },
    torso: cat(teeTorso(), wristband()),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      softCap(),
      softBrows(35),
      [
        S([[30, 38], [37, 35], [45, 38]], 0, "m"),
        S([[55, 38.5], [62, 33.5], [69, 36]], 0, "m"),
      ],
    ),
    eyes: { t: "ring", pos: [[38.5, 46], [61.5, 46]] },
    mouth: mouthSoft(),
    mark: "dots",
  }),

  // 9 — cant_do female
  9: def(9, "Can't do", "Asks for something outside the bot's limits", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f4cbb0", main: "#8b6bb5", hair: "#6a4838" },
    hat: { skin: "#e0a080", main: "#6f5294", hair: "#7a5644" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(LONG_HAIR, 1, "m", "hair")],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 10 — cant_do male
  10: def(10, "Can't do", "Asks kindly for something the bot can't do", {
    fy: 43,
    trk: 2.5,
    col: { skin: "#f0c4a0", main: "#6a8a9a", hair: "#c8c0b4" },
    hat: { skin: "#d99870", main: "#547480", hair: "#a8a094" },
    torso: sweaterTorso({ openCollar: true }),
    head: cat(
      [S(HEAD_OVAL, 1, "m", "skin")],
      [S([[30, 24], [40, 18], [50, 16], [60, 18], [70, 24], [62, 22], [50, 20], [38, 22]], 1, "m", "hair")],
      softBrows(33),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[39, 43], [61, 43]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 11 — two_requests female
  11: def(11, "Two requests", "Stacks two needs in one go", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f6c8a8", main: "#e08a4a", hair: "#4a3028" },
    hat: { skin: "#e09a70", main: "#c07030", hair: "#5a4034" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(CURLY_HAIR, 1, "m", "hair")],
      softBrows(34),
      NOSE_SHORT,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthSmile(),
    mark: "dots",
  }),

  // 12 — adversarial hood (classic)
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
    mouth: mouthGrin(),
    mark: "none",
  }),

  // 13 — fix_didnt_work (lookalike: shaved, thin moustache, tank)
  13: def(13, "Fix didn't work", "Tried the usual step; it failed", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#c9956e", main: "#f4f1ea", hair: "#2a2420" },
    hat: { skin: "#b07850", main: "#d8d4cc", hair: "#3a342e" },
    torso: tankTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      softBrows(34),
      thinMoustache(),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 46], [62, 46]] },
    mouth: mouthFlat(),
    mark: "anger",
  }),

  // 14 — non_technical female
  14: def(14, "Older, non-technical", "Needs plain words and patience", {
    fy: 43,
    trk: 2.5,
    col: { skin: "#f3c9ae", main: "#c4a574", hair: "#d0cbc2", lens: "#cdeaf3" },
    hat: { skin: "#e0a080", main: "#a88854", hair: "#b0aba2", lens: "#6bb7cf" },
    torso: sweaterTorso({ openCollar: true }),
    head: cat(
      [S(HEAD_OVAL, 1, "m", "skin")],
      [S(GREY_BOB, 1, "m", "hair")],
      softBrows(33),
      glasses(39, 43, 8),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[39, 43], [61, 43]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 15 — impatient female
  15: def(15, "Impatient", "Short temper, wants a person", {
    fy: 45,
    trk: 2.6,
    col: { skin: "#f2c0a0", main: "#d94a5a", hair: "#2c2018" },
    hat: { skin: "#e09068", main: "#b83848", hair: "#3c3028" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(BOB_HAIR, 1, "m", "hair", "sharp")],
      sharpBrows(),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 46], [62, 46]] },
    mouth: mouthFlat(),
    mark: "anger",
  }),

  // 16 — cooperative female
  16: def(16, "Cooperative", "Clear and ready to help the process", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f5cdb0", main: "#4a8f7a", hair: "#3a2820" },
    hat: { skin: "#e0a888", main: "#387860", hair: "#4a3830" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [
        S(
          [
            [28, 36], [26, 20], [36, 12], [50, 10], [64, 12], [74, 20], [72, 36],
            [64, 28], [50, 26], [36, 28],
          ],
          1,
          "m",
          "hair",
        ),
      ],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthSmile(),
    mark: "none",
  }),

  // 17 — own_words male
  17: def(17, "Own words", "Describes the problem without the bot's jargon", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#eec4a2", main: "#6b7c9a", hair: "#4a4038" },
    hat: { skin: "#d89a70", main: "#546480", hair: "#5a5048" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_OVAL, 1, "m", "skin")],
      [
        S([[28, 36], [26, 22], [36, 14], [50, 12], [64, 14], [74, 22], [72, 36], [60, 30], [40, 30]], 1, "m", "hair"),
        S([[36, 58], [40, 64], [50, 66], [60, 64], [64, 58], [58, 62], [50, 63], [42, 62]], 1, "m", "hair"),
      ],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 44], [62, 44]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 18 — own_words female
  18: def(18, "Own words", "Everyday language for a familiar problem", {
    fy: 44,
    trk: 2.5,
    col: { skin: "#f2c8ac", main: "#9a7a9a", hair: "#7a6a5a" },
    hat: { skin: "#de9e7e", main: "#7a5a7a", hair: "#8a7a6a" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(CURLY_HAIR, 1, "m", "hair")],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthSmile(),
    mark: "question",
  }),

  // 19 — side_question male
  19: def(19, "Side question", "Asks something else mid-task", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#efc2a0", main: "#5a6e8a", hair: "#2e2622" },
    hat: { skin: "#d99870", main: "#485870", hair: "#3e3632" },
    torso: hoodieTorso(false),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(SPIKY_HAIR, 1, "m", "hair", "sharp")],
      softBrows(35),
      NOSE_SHORT,
    ),
    eyes: { t: "ring", pos: [[38, 46], [62, 46]] },
    mouth: mouthUnsure(),
    mark: "question",
  }),

  // 20 — side_question female
  20: def(20, "Side question", "Glances sideways at another topic", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f4ccb0", main: "#7a90b0", hair: "#4a342c" },
    hat: { skin: "#e0a888", main: "#5a7090", hair: "#5a443c" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(PONYTAIL, 1, "m", "hair"), S(PONY_TAIL, 1, "m", "hair")],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "ring", pos: [[37, 45], [61, 46]] },
    mouth: mouthSoft(),
    mark: "question",
  }),

  // 21 — changes_mind male
  21: def(21, "Changes mind", "Starts one request, then switches", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f0c4a4", main: "#8a7a5a", hair: "#5a4838" },
    hat: { skin: "#d99a72", main: "#6a5a3a", hair: "#6a5848" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(MESSY_HAIR, 1, "m", "hair")],
      softBrows(35),
      NOSE_SHORT,
    ),
    eyes: { t: "ring", pos: [[38, 46], [62, 46]] },
    mouth: mouthUnsure(),
    mark: "dots",
  }),

  // 22 — changes_mind female
  22: def(22, "Changes mind", "Pivots partway through", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#f3c9ae", main: "#b07a8a", hair: "#3a2a24" },
    hat: { skin: "#de9e7e", main: "#905a6a", hair: "#4a3a34" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [S(BOB_HAIR, 1, "m", "hair")],
      softBrows(34),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 45], [62, 45]] },
    mouth: mouthUnsure(),
    mark: "dots",
  }),

  // 23 — questions_only (lookalike: two braids, dark collar)
  23: def(23, "Questions only", "Only wants information, nothing done", {
    fy: 44,
    trk: 2.4,
    col: { skin: "#f0d0bc", main: "#1c1a18", hair: "#1a1816" },
    hat: { skin: "#d8a890", main: "#0e0c0a", hair: "#2a2826" },
    torso: collaredDressTorso(),
    head: cat(
      [S(HEAD_NARROW, 1, "m", "skin")],
      [
        S([[30, 28], [34, 14], [50, 10], [66, 14], [70, 28], [60, 24], [40, 24]], 1, "m", "hair"),
        S(BRAIDS_L, 1, "m", "hair"),
        S(BRAIDS_R, 1, "m", "hair"),
      ],
      softBrows(33),
      NOSE_SHORT,
    ),
    eyes: { t: "dot", pos: [[38, 44], [62, 44]] },
    mouth: mouthFlat(),
    mark: "none",
  }),

  // 24 — questions_only male
  24: def(24, "Questions only", "Curious, thin, wants the how not the do", {
    fy: 43,
    trk: 2.4,
    col: { skin: "#edd0b8", main: "#6a7080", hair: "#b0a898", lens: "#dce8f0" },
    hat: { skin: "#d8a890", main: "#505660", hair: "#908880", lens: "#8aa0b0" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_NARROW, 1, "m", "skin")],
      [S([[32, 24], [40, 16], [50, 14], [60, 16], [68, 24], [58, 22], [42, 22]], 1, "m", "hair")],
      softBrows(32),
      roundGlasses(38, 43, 6.8),
      NOSE,
    ),
    eyes: { t: "dot", pos: [[38, 43], [62, 43]] },
    mouth: mouthSoft(),
    mark: "question",
  }),

  // 25 — fix_didnt_work female
  25: def(25, "Fix didn't work", "Already tried; needs the next step", {
    fy: 45,
    trk: 2.5,
    col: { skin: "#d4a078", main: "#c4b8a0", hair: "#f4efe4" },
    hat: { skin: "#b88058", main: "#a49880", hair: "#d8d4cc" },
    torso: teeTorso(),
    head: cat(
      [S(HEAD_SQUARE, 1, "m", "skin")],
      [S(HEADWRAP, 1, "m", "hair")],
      sharpBrows(),
      NOSE_SHORT,
    ),
    eyes: { t: "bar", pos: [[38, 46], [62, 46]] },
    mouth: mouthFlat(),
    mark: "anger",
  }),

  // 26 — vague_reference female
  26: def(26, "Vague reference", "Refers to 'my thing' without details", {
    fy: 46,
    trk: 2.5,
    col: { skin: "#f3ceb4", main: "#8a9ab4", hair: "#6a5a4a" },
    hat: { skin: "#de9e7e", main: "#6a7a94", hair: "#7a6a5a" },
    torso: sweaterTorso(),
    head: cat(
      [S(HEAD_SOFT, 1, "m", "skin")],
      [
        S(
          [
            [26, 40], [24, 24], [36, 12], [50, 8], [64, 12], [76, 24], [74, 40],
            [66, 28], [50, 22], [40, 28], [50, 18], [58, 14], [50, 12], [42, 16],
          ],
          1,
          "m",
          "hair",
        ),
      ],
      softBrows(35),
    ),
    eyes: { t: "ring", pos: [[38.5, 46], [61.5, 46]] },
    mouth: mouthSoft(),
    mark: "dots",
  }),
};

export const PERSONA_IDS = FACE_CATALOG.map((f) => f.id);

/** Prefer an exact face; otherwise fall back to a classic starter face. */
export function resolvePersonaId(id: number): PersonaId {
  if (PERSONAS[id]) return id;
  return 2;
}

export function getPersona(id: PersonaId): PersonaDef {
  return PERSONAS[resolvePersonaId(id)];
}

export { FACE_CATALOG, getFaceMeta } from "./catalog";
export type { FaceMeta, FaceGender } from "./catalog";

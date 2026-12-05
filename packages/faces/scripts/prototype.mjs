// Rewrites the face data in prototypes/persona-faces.html from
// packages/faces/src/personas.ts, so the prototype and the package stay the
// same drawing. Run: node packages/faces/scripts/prototype.mjs
import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { createJiti } from "jiti";

const root = fileURLToPath(new URL("../../../", import.meta.url));
const html = root + "prototypes/persona-faces.html";
const jiti = createJiti(import.meta.url);
const { PERSONAS, PERSONA_IDS } = await jiti.import("../src/personas.ts");

const MARKS = {
  none: "",
  question:
    '<text class="mk" x="86" y="22" font-size="28" font-weight="800" text-anchor="middle" font-family="Bricolage Grotesque, sans-serif">?</text>',
  anger:
    '<g class="mk"><path d="M76 14 Q80 15 80 19 M90 14 Q86 15 86 19 M76 26 Q80 25 80 21 M90 26 Q86 25 86 21" fill="none" stroke="currentColor" style="stroke:var(--acc)" stroke-width="2.6" stroke-linecap="round"/></g>',
  dots: '<g class="mk"><circle cx="72" cy="10" r="2.6"/><circle cx="81" cy="10" r="2.6"/><circle cx="90" cy="10" r="2.6"/></g>',
};

const strokes = (list) =>
  list.map((s) => ({ p: s.p.map(([x, y]) => [+x.toFixed(2), +y.toFixed(2)]), c: s.c ? 1 : 0, k: s.k, f: s.f, x: s.x, vl: s.vl ? 1 : 0, sh: s.sh ? 1 : 0 }));

const lines = PERSONA_IDS.map((id) => {
  const p = PERSONAS[id];
  const m = p.meta;
  const entry = {
    id, name: p.name, desc: p.desc, fy: p.fy, trk: p.trk, reaction: m.reaction,
    gender: m.gender, ageMin: m.ageMin, ageMax: m.ageMax, archetype: m.archetype,
    nod: m.nod ? 1 : 0, look: m.look, col: p.col, hat: p.hat,
    torso: strokes(p.torso), head: strokes(p.head), eyes: p.eyes, mouth: p.mouth, mk: MARKS[p.mark],
  };
  return "    " + JSON.stringify(entry) + ",";
});

const src = readFileSync(html, "utf8").split("\n");
const start = src.findIndex((l) => l.trim() === "var CH=[");
const end = src.findIndex((l, i) => i > start && l.trim() === "];");
if (start < 0 || end < 0) throw new Error("var CH=[ ... ]; not found in " + html);
src.splice(start + 1, end - start - 1, ...lines);
writeFileSync(html, src.join("\n"));
console.log(`wrote ${lines.length} faces to prototypes/persona-faces.html`);

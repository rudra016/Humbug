"use client";

import { useState, type CSSProperties, type ReactNode } from "react";
import { RotateCcw } from "lucide-react";
import { BotFace, PersonaFace } from "@humbug/faces";

/**
 * The landing hero: one real kind of conversation, replayed once on load.
 * Every line is in the DOM from the start and only fades in on a delay, so
 * the content never depends on the animation running (reduced motion shows
 * the finished chat straight away). "Replay" remounts the list.
 */

type Line =
  | { who: "persona"; at: number; text: ReactNode; tag?: Tag }
  | { who: "bot"; at: number; text: ReactNode; tag?: Tag };

type Tag = { at: number; tone: "warn" | "pass"; text: string };

const Portal = ({ children }: { children: ReactNode }) => (
  <mark className="rounded-[3px] bg-accent-wash px-0.5 text-ink">{children}</mark>
);

const LINES: Line[] = [
  { who: "persona", at: 0.3, text: "Hello, I’d like to see my latest bill please." },
  {
    who: "bot",
    at: 1.5,
    text: (
      <>
        Of course! You can find it in the <Portal>customer portal</Portal> under Billing.
      </>
    ),
  },
  {
    who: "persona",
    at: 3.1,
    text: "Um, what’s a customer portal?",
    tag: { at: 3.7, tone: "warn", text: "Stuck on “customer portal”" },
  },
  {
    who: "bot",
    at: 4.7,
    text: "Sorry, that’s the page on our website where your bills are kept. If you’d rather not use it, call us on 0800 555 0199, Monday to Friday, 9am to 5pm, and we’ll read your bill out to you.",
    tag: { at: 5.4, tone: "pass", text: "Unstuck in the next reply" },
  },
  { who: "persona", at: 6.5, text: "I’ll ring them. Thank you." },
];

const SCORES: { label: string; value: string; tone: "pass" | "ink" }[] = [
  { label: "Resolved", value: "Handed off", tone: "pass" },
  { label: "Understanding", value: "5 / 5", tone: "ink" },
  { label: "Only asked", value: "Pass", tone: "pass" },
  { label: "Recovery", value: "Pass", tone: "pass" },
];

const SCORES_AT = 7.4;

const at = (s: number) => ({ "--t": `${s}s` }) as CSSProperties;

export function HeroReplay() {
  const [take, setTake] = useState(0);

  return (
    <div className="rounded-card border border-line bg-card p-5 shadow-hairline sm:p-6">
      <div className="flex items-center gap-3">
        <PersonaFace persona={2} size={72} />
        <div className="min-w-0">
          <p className="font-display text-lg font-semibold tracking-tight">Wally Grey</p>
          <p className="text-[13px] text-ink-2">78 · not technical · wants his latest bill</p>
          <p className="text-[13px] text-ink-3">talking to Kettle Co support</p>
        </div>
      </div>

      <div key={take}>
        <ol className="mt-6 space-y-4" aria-label="Conversation">
          {LINES.map((line, i) => (
            <li key={i} className="replay" style={at(line.at)}>
              {line.who === "persona" ? (
                <div className="flex gap-3">
                  <div className="shrink-0 pt-0.5">
                    <PersonaFace persona={2} size={40} aria-label="" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <p className="text-[12px] font-medium text-ink-3">Wally</p>
                    <p className="mt-0.5 text-sm leading-relaxed text-ink">{line.text}</p>
                    {line.tag ? <LineTag tag={line.tag} /> : null}
                  </div>
                </div>
              ) : (
                <div className="flex gap-3">
                  <div className="shrink-0 pt-0.5">
                    <BotFace size={40} aria-label="" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <p className="text-[12px] font-medium text-ink-3">Bot</p>
                    <p className="mt-0.5 text-sm leading-relaxed text-ink">{line.text}</p>
                    {line.tag ? <LineTag tag={line.tag} /> : null}
                  </div>
                </div>
              )}
            </li>
          ))}
        </ol>

        <div className="mt-6 rounded-control bg-paper px-4 py-3">
          <div className="replay flex items-baseline justify-between gap-3" style={at(SCORES_AT)}>
            <p className="text-[13px] font-medium text-ink">
              Run 1 <span className="text-pass">passed</span>
            </p>
            <button
              type="button"
              onClick={() => setTake((t) => t + 1)}
              className="inline-flex items-center gap-1 text-[13px] text-ink-3 hover:text-ink"
            >
              <RotateCcw className="size-3.5" aria-hidden />
              Replay
            </button>
          </div>
          <dl className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1.5 sm:grid-cols-4">
            {SCORES.map((s, i) => (
              <div key={s.label} className="replay" style={at(SCORES_AT + 0.15 * (i + 1))}>
                <dt className="text-[12px] text-ink-3">{s.label}</dt>
                <dd
                  className={`text-[13px] font-medium tabular-nums ${s.tone === "pass" ? "text-pass" : "text-ink"}`}
                >
                  {s.value}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      </div>
    </div>
  );
}

function LineTag({ tag }: { tag: Tag }) {
  return (
    <p
      className={`replay mt-1.5 inline-flex rounded-full bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${
        tag.tone === "pass" ? "text-pass" : "text-warn"
      }`}
      style={at(tag.at)}
    >
      {tag.text}
    </p>
  );
}

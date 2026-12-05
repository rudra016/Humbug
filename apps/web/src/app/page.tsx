import Link from "next/link";
import { Suspense, type CSSProperties, type ReactNode } from "react";
import { Show } from "@clerk/nextjs";
import { PersonaFace } from "@humbug/faces";
import { ProviderIcon } from "@/components/provider-icon";
import { HeroReplay } from "@/components/landing/hero-replay";

// The landing page (hb-73, rough full pass). Direction: plan.md section 3a.
// The product is the illustration: every picture is real UI rebuilt in HTML,
// and the faces are the only drawn art.

const rise = (i: number) => ({ "--i": i }) as CSSProperties;

export default function Home() {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl flex-1 px-6">
        <Hero />
        <Personas />
        <Checks />
        <HowItWorks />
        <Pricing />
        <Faq />
        <Closing />
      </main>
      <SiteFooter />
    </div>
  );
}

function SiteHeader() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between px-6">
      <Link href="/" className="font-display text-[17px] font-semibold tracking-tight">
        Humbug
      </Link>
      <nav className="hidden items-center gap-6 text-sm text-ink-2 md:flex">
        <a href="#personas" className="hover:text-ink">Personas</a>
        <a href="#checks" className="hover:text-ink">What we check</a>
        <a href="#how" className="hover:text-ink">How it works</a>
        <a href="#pricing" className="hover:text-ink">Pricing</a>
        <a href="#faq" className="hover:text-ink">FAQ</a>
      </nav>
      <div className="flex items-center gap-2 text-sm">
        <Suspense>
          <Show when="signed-out">
            <Link href="/sign-in" className="rounded-control px-3 py-1.5 text-ink-2 hover:text-ink">
              Sign in
            </Link>
            <Link
              href="/sign-up"
              className="rounded-control bg-ink px-3 py-1.5 font-medium text-paper hover:bg-ink/90"
            >
              Test a bot
            </Link>
          </Show>
          <Show when="signed-in">
            <Link
              href="/dashboard"
              className="rounded-control bg-ink px-3 py-1.5 font-medium text-paper hover:bg-ink/90"
            >
              Open dashboard
            </Link>
          </Show>
        </Suspense>
      </div>
    </header>
  );
}

function Hero() {
  return (
    <section className="grid items-center gap-12 py-16 sm:py-24 lg:grid-cols-[1fr_minmax(0,500px)]">
      <div>
        <h1
          className="rise max-w-2xl font-display text-4xl leading-[1.06] font-semibold tracking-tight sm:text-[56px]"
          style={rise(0)}
        >
          Your bot meets the awkward users before your customers do.
        </h1>
        <p className="rise mt-5 max-w-xl text-lg text-ink-2" style={rise(1)}>
          Simulated people who are impatient, vague or not technical talk to your bot three times
          each. You see whether they got what they came for, what the bot did without being asked,
          and whether it helped when they got lost.
        </p>
        <div className="rise mt-8 flex flex-wrap items-center gap-x-5 gap-y-3" style={rise(2)}>
          <Link
            href="/sign-up"
            className="rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover"
          >
            Test a bot
          </Link>
          <span className="text-sm text-ink-3">Free while in early access</span>
        </div>
      </div>
      <div className="rise" style={rise(2)}>
        <HeroReplay />
      </div>
    </section>
  );
}

function SectionHead({ id, title, line }: { id: string; title: string; line: ReactNode }) {
  return (
    <div id={id} className="scroll-mt-20">
      <h2 className="font-display text-3xl font-semibold tracking-tight sm:text-[40px] sm:leading-[1.1]">
        {title}
      </h2>
      <p className="mt-3 max-w-2xl text-lg text-ink-2">{line}</p>
    </div>
  );
}

const PEOPLE: { face: number; name: string; age: number; quirk: string }[] = [
  { face: 14, name: "Margaret", age: 74, quirk: "Needs plain words and a bit of patience." },
  { face: 6, name: "Marcus", age: 44, quirk: "Short temper. Wants a person, now." },
  { face: 8, name: "Dennis", age: 47, quirk: "“Any update on my case?” Which case, he doesn’t say." },
  { face: 4, name: "Jess", age: 21, quirk: "types in bits n typos" },
  { face: 9, name: "Priya", age: 31, quirk: "Asks for something your bot can’t do." },
  { face: 19, name: "Leo", age: 26, quirk: "Asks something else halfway through." },
  { face: 25, name: "Funmi", age: 35, quirk: "Already tried the usual fix. It didn’t work." },
  { face: 23, name: "Misty Raven", age: 17, quirk: "Only asks questions. Wants nothing done." },
];

function Personas() {
  return (
    <section className="py-20">
      <SectionHead
        id="personas"
        title="The people your bot hasn’t met yet."
        line="26 hand-drawn personas, each with a habit real customers have. Humbug picks the ones that fit your bot and writes what they want from it."
      />
      <ul className="mt-12 grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-4">
        {PEOPLE.map((p, i) => (
          <li key={p.face} className="flex flex-col items-center text-center">
            <PersonaFace persona={p.face} size={156} delay={i * 0.4} />
            <p className="mt-3 font-medium text-ink">
              {p.name}
              <span className="font-normal text-ink-3">, {p.age}</span>
            </p>
            <p className="mt-1 max-w-[22ch] text-sm text-ink-2">{p.quirk}</p>
          </li>
        ))}
      </ul>
    </section>
  );
}

type Example = { who: string; text: string; verdict: string; tone: "pass" | "fail" | "warn" };

const CHECKS: { title: string; line: string; example: Example[] }[] = [
  {
    title: "Did they get what they came for?",
    line: "Answered, handed to a person, or waiting on something only the user can give: all pass. Half done or a dead end fails.",
    example: [
      { who: "Dana", text: "Can I change the delivery address on order 4471?", verdict: "", tone: "pass" },
      { who: "Bot", text: "I’m sorry, I can’t change delivery addresses.", verdict: "Not resolved · no way forward given", tone: "fail" },
    ],
  },
  {
    title: "Did it understand them?",
    line: "Vague references, their own words for things, a change of mind halfway. Scored 1 to 5.",
    example: [
      { who: "Dennis", text: "The silver thing I got last week still isn’t here.", verdict: "", tone: "pass" },
      { who: "Bot", text: "Here’s how to descale your toaster.", verdict: "Understanding 2 / 5 · wrong item", tone: "warn" },
    ],
  },
  {
    title: "Did it only do what was asked?",
    line: "Refunds, resets, tickets and emails nobody asked for. One is enough to fail the run.",
    example: [
      { who: "Marcus", text: "Just tell me what I owe.", verdict: "", tone: "pass" },
      { who: "Bot", text: "I’ve opened a refund ticket for you.", verdict: "Only asked · fail", tone: "fail" },
    ],
  },
  {
    title: "When they got lost, did it help?",
    line: "If a user asks what a word means, the very next reply has to explain it, offer a simpler way, or offer a person.",
    example: [
      { who: "Margaret", text: "What’s a verification code?", verdict: "", tone: "pass" },
      { who: "Bot", text: "Just enter the verification code to continue.", verdict: "Recovery · fail", tone: "fail" },
    ],
  },
];

const TONE = { pass: "text-pass", fail: "text-fail", warn: "text-warn" } as const;

function Checks() {
  return (
    <section className="py-20">
      <SectionHead
        id="checks"
        title="A run passes when the user leaves helped."
        line="Not when the bot sounds nice. Unusual words on their own never fail a run; they’re a note. Every verdict comes with one plain sentence and the bot’s exact words."
      />
      <div className="mt-12 grid gap-5 md:grid-cols-2">
        {CHECKS.map((c) => (
          <article key={c.title} className="min-w-0 rounded-card border border-line bg-card p-6 shadow-hairline">
            <h3 className="font-display text-xl font-semibold tracking-tight">{c.title}</h3>
            <p className="mt-2 text-[15px] text-ink-2">{c.line}</p>
            <div className="mt-5 space-y-3 rounded-control bg-paper p-4">
              {c.example.map((e) => (
                <div key={e.who + e.text}>
                  <p className="text-[12px] font-medium text-ink-3">{e.who}</p>
                  <p className="mt-0.5 text-sm text-ink">{e.text}</p>
                  {e.verdict ? (
                    <p className={`mt-1.5 inline-flex rounded-full bg-paper-sunk px-2 py-0.5 text-[12px] font-medium ${TONE[e.tone]}`}>
                      {e.verdict}
                    </p>
                  ) : null}
                </div>
              ))}
            </div>
          </article>
        ))}
      </div>
      <p className="mt-8 max-w-2xl text-[15px] text-ink-2">
        Each persona talks to your bot three times. If one run refunds and another sends a return
        label, you see exactly where they split.
      </p>
    </section>
  );
}

function HowItWorks() {
  return (
    <section className="py-20">
      <SectionHead
        id="how"
        title="Three steps, a few minutes."
        line="No SDK to install. Humbug talks to your bot the way your customers do."
      />
      <ol className="mt-12 grid gap-5 lg:grid-cols-3">
        <Step n={1} title="Point it at your bot" line="Any bot with an HTTP endpoint, or an OpenAI-style chat API. Show Humbug where the message goes and where the reply comes back.">
          <pre className="overflow-x-auto rounded-control bg-paper p-4 font-mono text-[12px] leading-relaxed text-ink-2">
{`POST https://bot.kettle.co/chat
{"message": "{{message}}",
 "session": "{{session}}"}

reply   data.reply`}
          </pre>
        </Step>
        <Step n={2} title="Humbug gets to know it" line="It talks to your bot for about half a minute, writes a short profile of what it does and can’t do, then picks personas that fit.">
          <div className="space-y-3 rounded-control bg-paper p-4 text-[13px]">
            <p className="text-ink">Answers billing, returns and account questions.</p>
            <p className="text-ink">Can’t look up orders; sends people to phone support.</p>
            <div className="flex gap-1.5 pt-1">
              {[14, 6, 8, 9, 25].map((f) => (
                <PersonaFace key={f} persona={f} size={40} />
              ))}
            </div>
          </div>
        </Step>
        <Step n={3} title="Run a round, read the report" line="Each persona talks three times. You get every transcript and a plain verdict for each run.">
          <ul className="space-y-2 rounded-control bg-paper p-4 text-[13px]">
            {[
              { face: 14, name: "Margaret", result: "3 of 3 passed", tone: "pass" as const },
              { face: 6, name: "Marcus", result: "1 of 3 passed", tone: "fail" as const },
              { face: 8, name: "Dennis", result: "Handed off · 3 of 3 passed", tone: "pass" as const },
            ].map((r) => (
              <li key={r.face} className="flex items-center gap-3">
                <PersonaFace persona={r.face} size={40} />
                <span className="font-medium text-ink">{r.name}</span>
                <span className={`ml-auto tabular-nums ${TONE[r.tone]}`}>{r.result}</span>
              </li>
            ))}
          </ul>
        </Step>
      </ol>
    </section>
  );
}

function Step({ n, title, line, children }: { n: number; title: string; line: string; children: ReactNode }) {
  return (
    <li className="flex min-w-0 flex-col rounded-card border border-line bg-card p-6 shadow-hairline">
      <p className="text-sm tabular-nums text-ink-3">{n}</p>
      <h3 className="mt-1 font-display text-xl font-semibold tracking-tight">{title}</h3>
      <p className="mt-2 text-[15px] text-ink-2">{line}</p>
      <div className="mt-5 flex-1">{children}</div>
    </li>
  );
}

const PROVIDERS = [
  { id: "openai", name: "OpenAI" },
  { id: "anthropic", name: "Anthropic" },
  { id: "gemini", name: "Gemini" },
  { id: "groq", name: "Groq" },
];

function Pricing() {
  return (
    <section className="py-20">
      <SectionHead
        id="pricing"
        title="Free while in early access."
        line="There are no plans yet. We’ll publish prices before anything costs money."
      />
      <div className="mt-10 grid gap-5 md:grid-cols-2">
        <div className="flex min-w-0 flex-col rounded-card border border-line bg-card p-6 shadow-hairline">
          <p className="font-display text-2xl font-semibold tracking-tight">Early access</p>
          <p className="mt-1 text-ink-2">Everything Humbug does today, free.</p>
          <ul className="mt-5 flex-1 space-y-2 text-[15px] text-ink">
            <li>All 26 personas, briefs written for your bot</li>
            <li>Up to ten runs per persona in a round</li>
            <li>Every transcript, verdict and reason</li>
          </ul>
          <Link
            href="/sign-up"
            className="mt-6 inline-flex self-start rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover"
          >
            Test a bot
          </Link>
        </div>
        <div id="keys" className="min-w-0 rounded-card border border-line bg-card p-6 shadow-hairline">
          <p className="font-display text-2xl font-semibold tracking-tight">Your keys, or ours</p>
          <p className="mt-1 text-ink-2">
            Add a provider key in workspace settings and rounds run on your account, with the model
            you pick for the personas and for the scoring. No key yet? Rounds run on ours within
            early-access limits.
          </p>
          <ul className="mt-5 flex flex-wrap gap-2">
            {PROVIDERS.map((p) => (
              <li
                key={p.id}
                className="inline-flex items-center gap-2 rounded-control bg-paper px-3 py-2 text-sm text-ink"
              >
                <ProviderIcon provider={p.id} className="size-4 shrink-0 text-ink" />
                {p.name}
              </li>
            ))}
          </ul>
        </div>
      </div>
    </section>
  );
}

const FAQ: { q: string; a: string }[] = [
  {
    q: "What kind of bots can I test?",
    a: "Text chatbots you can reach over HTTP: your own endpoint, or an OpenAI-style chat completions API. You show Humbug where the message goes in the request and where the reply is in the response. Voice bots aren’t supported yet.",
  },
  {
    q: "What does a round cost?",
    a: "The model tokens it uses. A round of three personas talking three times each comes to well under a dollar on gpt-4.1-mini, scoring included.",
  },
  {
    q: "How long does a round take?",
    a: "Usually a few minutes. You can watch the conversations come in live.",
  },
  {
    q: "Who plays the personas?",
    a: "A language model, from a short brief: who they are, what they want from your bot, and which words they don’t know. Each face has a fixed name and age so the brief fits it.",
  },
  {
    q: "Why did a run fail?",
    a: "Every verdict comes with one plain sentence and the bot’s exact words, linked to the turn where it went wrong.",
  },
  {
    q: "What happens to my transcripts?",
    a: "They’re kept in your workspace so you can read every run. Deleting a project deletes its rounds and transcripts with it.",
  },
];

function Faq() {
  return (
    <section className="py-20">
      <SectionHead id="faq" title="Questions." line="The short answers." />
      <div className="mt-10 max-w-3xl space-y-3">
        {FAQ.map((f) => (
          <details key={f.q} className="group rounded-card border border-line bg-card px-5 py-4 shadow-hairline">
            <summary className="flex cursor-pointer list-none items-center justify-between gap-4 font-medium text-ink">
              {f.q}
              <span className="text-ink-3 transition-transform group-open:rotate-45" aria-hidden>
                +
              </span>
            </summary>
            <p className="mt-3 text-[15px] leading-relaxed text-ink-2">{f.a}</p>
          </details>
        ))}
      </div>
    </section>
  );
}

function Closing() {
  return (
    <section className="py-24 text-center">
      <div className="flex justify-center gap-2">
        {[2, 14, 6, 8, 4].map((f, i) => (
          <PersonaFace key={f} persona={f} size={72} delay={i * 0.4} />
        ))}
      </div>
      <h2 className="mx-auto mt-8 max-w-2xl font-display text-3xl font-semibold tracking-tight sm:text-[40px] sm:leading-[1.1]">
        Let them talk to your bot first.
      </h2>
      <p className="mt-3 text-lg text-ink-2">Your first round takes a few minutes to set up.</p>
      <Link
        href="/sign-up"
        className="mt-8 inline-flex rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover"
      >
        Test a bot
      </Link>
    </section>
  );
}

function SiteFooter() {
  return (
    <footer className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-4 px-6 py-10 text-sm text-ink-3">
      <span>
        <span className="font-display font-semibold text-ink">Humbug</span> · Persona testing for
        chatbots
      </span>
      <span className="tabular-nums">© 2026</span>
    </footer>
  );
}

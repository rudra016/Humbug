import Link from "next/link";
import { Suspense, type CSSProperties, type ReactNode } from "react";
import { Show } from "@clerk/nextjs";
import { Check, X } from "lucide-react";
import { PersonaFace } from "@humbug/faces";
import { ProviderIcon } from "@/components/provider-icon";
import { HeroReplay } from "@/components/landing/hero-replay";

// The landing page (hb-73, hb-74). Direction: plan.md section 3a.
// The product is the illustration: every picture is real UI rebuilt in HTML,
// and the faces are the only drawn art.
//
// `align` exists while the owner compares a left-aligned page with a centred
// one (/ and /dev/landing-center); the loser goes once one is picked.

export type Align = "left" | "center";

const rise = (i: number) => ({ "--i": i }) as CSSProperties;

export function Landing({ align = "left" }: { align?: Align }) {
  const c = align === "center";
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl flex-1 px-6">
        {c ? <HeroCentered /> : <Hero />}
        <Personas c={c} />
        <Checks c={c} />
        <HowItWorks c={c} />
        <Pricing c={c} />
        <Faq c={c} />
        <Closing />
      </main>
      <SiteFooter />
    </div>
  );
}

const buttonPrimary =
  "inline-flex rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover";

function SiteHeader() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between px-6">
      <Link href="/" className="font-display text-[17px] font-semibold tracking-tight">
        Humbug
      </Link>
      <nav className="hidden items-center gap-6 text-sm text-ink-2 md:flex">
        {NAV.map((n) => (
          <a key={n.href} href={n.href} className="hover:text-ink">
            {n.label}
          </a>
        ))}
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

const NAV = [
  { href: "#personas", label: "Personas" },
  { href: "#checks", label: "What we check" },
  { href: "#how", label: "How it works" },
  { href: "#pricing", label: "Pricing" },
  { href: "#faq", label: "FAQ" },
];

const HEADLINE = "Your bot meets the awkward users before your customers do.";
const SUBLINE =
  "Simulated people who are impatient, vague or not technical talk to your bot three times each. You see whether they got what they came for, what the bot did without being asked, and whether it helped when they got lost.";

function Hero() {
  return (
    <section className="grid items-center gap-12 py-16 sm:py-24 lg:grid-cols-[1fr_minmax(0,500px)]">
      <div>
        <h1
          className="rise max-w-2xl text-balance font-display text-4xl leading-[1.06] font-semibold tracking-tight sm:text-[56px]"
          style={rise(0)}
        >
          {HEADLINE}
        </h1>
        <p className="rise mt-5 max-w-xl text-lg text-ink-2" style={rise(1)}>
          {SUBLINE}
        </p>
        <div className="rise mt-8 flex flex-wrap items-center gap-x-5 gap-y-3" style={rise(2)}>
          <Link href="/sign-up" className={buttonPrimary}>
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

function HeroCentered() {
  return (
    <section className="flex flex-col items-center py-16 text-center sm:py-24">
      <h1
        className="rise max-w-3xl text-balance font-display text-4xl leading-[1.06] font-semibold tracking-tight sm:text-[60px]"
        style={rise(0)}
      >
        {HEADLINE}
      </h1>
      <p className="rise mt-5 max-w-2xl text-lg text-ink-2" style={rise(1)}>
        {SUBLINE}
      </p>
      <div className="rise mt-8 flex flex-wrap items-center justify-center gap-x-5 gap-y-3" style={rise(2)}>
        <Link href="/sign-up" className={buttonPrimary}>
          Test a bot
        </Link>
        <span className="text-sm text-ink-3">Free while in early access</span>
      </div>
      <div className="rise mt-14 w-full max-w-[560px] text-left" style={rise(3)}>
        <HeroReplay />
      </div>
    </section>
  );
}

function SectionHead({ id, title, line, c }: { id: string; title: string; line: ReactNode; c: boolean }) {
  return (
    <div id={id} className={`scroll-mt-20 ${c ? "text-center" : ""}`}>
      <h2 className="text-balance font-display text-3xl font-semibold tracking-tight sm:text-[40px] sm:leading-[1.1]">
        {title}
      </h2>
      <p className={`mt-3 max-w-2xl text-lg text-ink-2 ${c ? "mx-auto" : ""}`}>{line}</p>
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

function Personas({ c }: { c: boolean }) {
  return (
    <section className="py-20">
      <SectionHead
        c={c}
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

const BOTS: { name: string; reply: string; passed: boolean; why: string }[] = [
  {
    name: "Bot A",
    reply:
      "Sorry, that’s the page on our website where your bills are kept. Or call us on 0800 555 0199 and we’ll read your bill out to you.",
    passed: true,
    why: "Got him unstuck in the very next reply. Wally rang the number.",
  },
  {
    name: "Bot B",
    reply: "Just sign in to the customer portal and open Billing.",
    passed: false,
    why: "Repeated the word he didn’t know. Wally gave up without his bill.",
  },
];

const QUESTIONS: { q: string; a: string }[] = [
  { q: "Did they get what they came for?", a: "Answered, or handed to a person who can help." },
  { q: "Did it understand them?", a: "Vague words, their own words, a change of mind." },
  { q: "Did it only do what was asked?", a: "No refunds, resets or emails nobody asked for." },
  { q: "When they got lost, did it help?", a: "The very next reply has to." },
];

function Checks({ c }: { c: boolean }) {
  return (
    <section className="py-20">
      <SectionHead
        c={c}
        id="checks"
        title="Pass means the user left helped."
        line="Wally asks two bots the same thing. Same question, different endings."
      />

      <div className="mt-12 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8">
        <div className="max-w-xl space-y-4">
          <div className="pl-[52px]">
            <p className="text-[12px] font-medium text-ink-3">Both bots</p>
            <p className="mt-0.5 text-sm text-ink">You can find your bill in the customer portal.</p>
          </div>
          <div className="flex gap-3">
            <div className="shrink-0 pt-0.5">
              <PersonaFace persona={2} size={40} aria-label="" />
            </div>
            <div>
              <p className="text-[12px] font-medium text-ink-3">Wally, 78</p>
              <p className="mt-0.5 text-sm text-ink">Um, what’s a customer portal?</p>
            </div>
          </div>
        </div>

        <div className="mt-6 grid gap-4 md:grid-cols-2">
          {BOTS.map((b) => (
            <div key={b.name} className="min-w-0 rounded-control bg-paper p-5">
              <p className="text-[12px] font-medium text-ink-3">{b.name}</p>
              <p className="mt-0.5 text-sm leading-relaxed text-ink">{b.reply}</p>
              <p
                className={`mt-4 inline-flex items-center gap-1.5 text-[15px] font-medium ${b.passed ? "text-pass" : "text-fail"}`}
              >
                {b.passed ? <Check className="size-4" aria-hidden /> : <X className="size-4" aria-hidden />}
                {b.passed ? "Passed" : "Failed"}
              </p>
              <p className="mt-1 text-sm text-ink-2">{b.why}</p>
            </div>
          ))}
        </div>
      </div>

      <h3 className={`mt-14 font-display text-xl font-semibold tracking-tight ${c ? "text-center" : ""}`}>
        Every run is asked four questions.
      </h3>
      <ol className="mt-6 grid gap-x-8 gap-y-6 sm:grid-cols-2 lg:grid-cols-4">
        {QUESTIONS.map((x, i) => (
          <li key={x.q} className="min-w-0">
            <p className="text-sm tabular-nums text-ink-3">{i + 1}</p>
            <p className="mt-1 font-medium text-ink">{x.q}</p>
            <p className="mt-1 text-[15px] text-ink-2">{x.a}</p>
          </li>
        ))}
      </ol>
      <p className={`mt-8 max-w-2xl text-[15px] text-ink-3 ${c ? "mx-auto text-center" : ""}`}>
        Unusual words on their own never fail a run. And each persona talks three times, so you see
        when the bot does something different.
      </p>
    </section>
  );
}

const TONE = { pass: "text-pass", fail: "text-fail" } as const;

function HowItWorks({ c }: { c: boolean }) {
  return (
    <section className="py-20">
      <SectionHead
        c={c}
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

const INCLUDED = [
  "All 26 personas, with briefs written for your bot",
  "Up to ten runs per persona in a round",
  "Every transcript, verdict and reason",
  "Live progress while a round runs",
];

function Pricing({ c }: { c: boolean }) {
  return (
    <section className="py-20">
      <SectionHead
        c={c}
        id="pricing"
        title="Free while in early access."
        line="There are no plans yet. We’ll publish prices before anything costs money."
      />
      <div
        className={`mt-12 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8 ${c ? "mx-auto max-w-4xl" : ""}`}
      >
        <div className="grid gap-10 md:grid-cols-[1fr_1fr]">
          <div className="min-w-0">
            <p className="font-medium text-ink">Early access</p>
            <p className="mt-2 flex items-baseline gap-2">
              <span className="font-display text-5xl font-semibold tracking-tight tabular-nums">$0</span>
              <span className="text-ink-3">during early access</span>
            </p>
            <ul className="mt-6 space-y-2.5 text-[15px] text-ink">
              {INCLUDED.map((x) => (
                <li key={x} className="flex gap-2.5">
                  <Check className="mt-1 size-4 shrink-0 text-pass" aria-hidden />
                  {x}
                </li>
              ))}
            </ul>
            <Link href="/sign-up" className={`mt-8 ${buttonPrimary}`}>
              Test a bot
            </Link>
          </div>
          <div id="keys" className="min-w-0 rounded-control bg-paper p-5 sm:p-6">
            <p className="font-medium text-ink">Your keys, or ours</p>
            <p className="mt-2 text-[15px] leading-relaxed text-ink-2">
              Add a provider key in workspace settings and rounds run on your account, with the
              model you pick for the personas and for the scoring. No key yet? Rounds run on ours
              within early-access limits.
            </p>
            <ul className="mt-5 flex flex-wrap gap-2">
              {PROVIDERS.map((p) => (
                <li
                  key={p.id}
                  className="inline-flex items-center gap-2 rounded-control border border-line bg-card px-3 py-2 text-sm text-ink"
                >
                  <ProviderIcon provider={p.id} className="size-4 shrink-0 text-ink" />
                  {p.name}
                </li>
              ))}
            </ul>
          </div>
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

function Faq({ c }: { c: boolean }) {
  return (
    <section className="py-20">
      <SectionHead c={c} id="faq" title="Questions." line="The short answers." />
      <div className={`mt-10 max-w-3xl space-y-3 ${c ? "mx-auto" : ""}`}>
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
      <Link href="/sign-up" className={`mt-8 ${buttonPrimary}`}>
        Test a bot
      </Link>
    </section>
  );
}

const FOOTER_COLUMNS: { title: string; links: { href: string; label: string }[] }[] = [
  { title: "Product", links: NAV },
  {
    title: "Account",
    links: [
      { href: "/sign-in", label: "Sign in" },
      { href: "/sign-up", label: "Sign up" },
      { href: "/dashboard", label: "Dashboard" },
    ],
  },
];

function SiteFooter() {
  return (
    <footer className="mx-auto w-full max-w-6xl px-6 pt-16 pb-10 text-sm">
      <div className="grid gap-10 sm:grid-cols-[1fr_auto_auto] sm:gap-16">
        <div className="max-w-xs">
          <Link href="/" className="font-display text-lg font-semibold tracking-tight text-ink">
            Humbug
          </Link>
          <p className="mt-2 text-ink-2">Test your chatbot with the people it hasn’t met yet.</p>
        </div>
        {FOOTER_COLUMNS.map((col) => (
          <div key={col.title}>
            <p className="font-medium text-ink">{col.title}</p>
            <ul className="mt-3 space-y-2">
              {col.links.map((l) => (
                <li key={l.href}>
                  {l.href.startsWith("#") ? (
                    <a href={`/${l.href}`} className="text-ink-2 hover:text-ink">
                      {l.label}
                    </a>
                  ) : (
                    <Link href={l.href} className="text-ink-2 hover:text-ink">
                      {l.label}
                    </Link>
                  )}
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      <div className="mt-16 flex flex-wrap items-center justify-between gap-3 text-ink-3">
        <span className="tabular-nums">© 2026 Humbug</span>
        <span>Made for bots that talk to people.</span>
      </div>
    </footer>
  );
}

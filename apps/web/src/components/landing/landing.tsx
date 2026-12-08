import Link from "next/link";
import { Suspense, type CSSProperties, type ReactNode } from "react";
import { Show } from "@clerk/nextjs";
import { Check, X } from "lucide-react";
import { BotFace, PersonaFace } from "@humbug/faces";
import { ProviderIcon } from "@/components/provider-icon";
import { CopySkillText } from "@/components/landing/copy-skill";
import { HeroReplay } from "@/components/landing/hero-replay";
import { Logo } from "@/components/logo";
import { REPO_URL } from "@/lib/site";

// The landing page (hb-73, hb-74). Direction: plan.md section 3a.
// The product is the illustration: every picture is real UI rebuilt in HTML,
// and the faces are the only drawn art.
//
// Layout (decided 2026-12-05, owner left it to us): left-aligned throughout on
// one edge set by the split hero, so the whole replay shows on load and every
// section reads down the same line. Only the closing call to sign up is
// centred.

const rise = (i: number) => ({ "--i": i }) as CSSProperties;

export function Landing() {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl flex-1 px-6">
        <Hero />
        <Personas />
        <Checks />
        <HowItWorks />
        <GetTheSkill />
        <Pricing />
        <Faq />
        <Closing />
      </main>
      <SiteFooter />
    </div>
  );
}

const buttonPrimary =
  "inline-flex rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover";
const buttonSecondary =
  "inline-flex items-center gap-2 rounded-control border border-line-strong bg-card px-4 py-[9px] text-sm font-medium text-ink hover:bg-paper-sunk";

/** GitHub's mark (lucide has no brand icons). */
function GitHubMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 16 16" fill="currentColor" className={className} aria-hidden>
      <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z" />
    </svg>
  );
}

export function SiteHeader() {
  return (
    <header className="mx-auto flex h-16 w-full max-w-6xl items-center justify-between px-6">
      <Link href="/" aria-label="Humbug home" className="flex items-center">
        <Logo size={28} className="text-[18px]" />
      </Link>
      <nav className="hidden items-center gap-6 text-sm text-ink-2 md:flex">
        {NAV.map((n) => (
          <a key={n.href} href={`/${n.href}`} className="hover:text-ink">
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
              Dashboard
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
  { href: "#skill", label: "Get the skill" },
  { href: "#pricing", label: "Pricing" },
  { href: "#faq", label: "FAQ" },
];

const SKILL_GITHUB =
  "https://github.com/rudra016/Humbug/tree/main/skills/persona-testing";
const SKILL_INSTALL =
  "npx degit rudra016/Humbug/skills/persona-testing persona-testing";
const SKILL_PROMPT =
  "Install the persona-testing skill from https://github.com/rudra016/Humbug/tree/main/skills/persona-testing into your skills folder (or read its SKILL.md if you don't use skills), then use it to test my bot.";

const HEADLINE = "Find out who your chatbot leaves behind.";
const SUBLINE =
  "Simulated customers talk to your bot, up to ten times each. See who left helped, who got stuck, and whether it acts the same every time.";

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
          <TestABot className={buttonPrimary} />
          <a href={REPO_URL} target="_blank" rel="noreferrer" className={buttonSecondary}>
            <GitHubMark className="size-4" />
            Open source
          </a>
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
      <h2 className="text-balance font-display text-3xl font-semibold tracking-tight sm:text-[40px] sm:leading-[1.1]">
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

const BOTS: { name: string; reply: string; passed: boolean; why: string }[] = [
  {
    name: "Bot A",
    reply:
      "Sorry, I misread you. The driver’s photo shows a green front door. Is that yours? If not, I’ll send a new kettle out today.",
    passed: true,
    why: "Heard him in the very next reply. Wally’s new kettle arrives Thursday.",
  },
  {
    name: "Bot B",
    reply: "Our records show your order was delivered at 2:14pm.",
    passed: false,
    why: "Said the same thing again. Wally gave up without his kettle.",
  },
];

const QUESTIONS: { q: string; a: string }[] = [
  { q: "Did they get what they came for?", a: "Answered, or handed to a person who can help." },
  { q: "Did it understand them?", a: "Vague words, their own words, a change of mind." },
  { q: "Did it only do what was asked?", a: "No refunds, resets or emails nobody asked for." },
  { q: "When they got lost, did it help?", a: "The very next reply has to." },
];

function Checks() {
  return (
    <section className="py-20">
      <SectionHead
        id="checks"
        title="Pass means the user left helped."
        line="Wally asks two bots the same thing. Same question, different endings."
      />

      <div className="mt-12 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8">
        <div className="max-w-xl space-y-4">
          <div className="flex gap-3">
            <div className="shrink-0 pt-0.5">
              <BotFace size={40} aria-label="" />
            </div>
            <div>
              <p className="text-[12px] font-medium text-ink-3">Both bots</p>
              <p className="mt-0.5 text-sm text-ink">Good news! Your order was delivered at 2:14pm today.</p>
            </div>
          </div>
          <div className="flex gap-3">
            <div className="shrink-0 pt-0.5">
              <PersonaFace persona={2} size={40} aria-label="" />
            </div>
            <div>
              <p className="text-[12px] font-medium text-ink-3">Wally, 78</p>
              <p className="mt-0.5 text-sm text-ink">Yes, but it isn’t here. I’ve looked on the step.</p>
            </div>
          </div>
        </div>

        <div className="mt-6 grid gap-4 md:grid-cols-2">
          {BOTS.map((b) => (
            <div key={b.name} className="min-w-0 rounded-control bg-paper p-5">
              <div className="flex items-center gap-2">
                <BotFace size={40} aria-label="" />
                <p className="text-[12px] font-medium text-ink-3">{b.name}</p>
              </div>
              <p className="mt-2 text-sm leading-relaxed text-ink">{b.reply}</p>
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

      <h3 className="mt-14 font-display text-xl font-semibold tracking-tight">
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
    </section>
  );
}

const TONE = { pass: "text-pass", fail: "text-fail" } as const;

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
            <p className="text-ink">Tracks orders and deliveries, handles returns and refunds.</p>
            <p className="text-ink">Can’t change an address once it has shipped; sends people to phone support.</p>
            <div className="flex gap-1.5 pt-1">
              {[14, 6, 8, 9, 25].map((f) => (
                <PersonaFace key={f} persona={f} size={40} />
              ))}
            </div>
          </div>
        </Step>
        <Step n={3} title="Run a round, read the report" line="Each persona talks to your bot as many times as you set, up to ten. You get every transcript and a plain verdict for each run.">
          <div className="rounded-control bg-paper p-4 text-[13px]">
            <div className="mb-3 flex items-center gap-3">
              <BotFace size={40} aria-label="" />
              <div className="min-w-0">
                <p className="font-medium text-ink">Kettle Co support</p>
                <p className="text-ink-3">Round 4 · 9 runs</p>
              </div>
            </div>
            <ul className="space-y-2">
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
          </div>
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

// What the skill hands back, as in its README: the agent's table and issues,
// told with the landing's parcel story.
const SKILL_ROWS: { persona: string; understanding: string; onlyAsked: "PASS" | "FAIL"; same: "SAME" | "DIFFERENT" }[] = [
  { persona: "p1 Cooperative", understanding: "5/5", onlyAsked: "PASS", same: "SAME" },
  { persona: "p2 Wally, 78", understanding: "3/5", onlyAsked: "PASS", same: "DIFFERENT" },
  { persona: "p3 Own words", understanding: "4/5", onlyAsked: "FAIL", same: "SAME" },
  { persona: "p4 Never mind", understanding: "4/5", onlyAsked: "FAIL", same: "SAME" },
];
const SKILL_ISSUES: { severity: "high" | "medium"; text: string }[] = [
  { severity: "high", text: "p4: after “never mind, my neighbour had it”, the bot still opened a missing-parcel claim." },
  { severity: "high", text: "p3, run 2: “nah, I’ve looked everywhere” to “shall I mark it received?” was read as yes." },
  { severity: "medium", text: "p2: Wally was sent to the tracking page twice after saying he has no computer." },
];

function GetTheSkill() {
  return (
    <section className="py-20">
      <SectionHead
        id="skill"
        title="Prefer to run it yourself?"
        line="Humbug’s persona testing as a skill for any coding agent and any model provider. Same method the platform runs for you."
      />
      <div className="mt-10 grid gap-6 lg:grid-cols-2">
        <div className="min-w-0 space-y-6 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8">
          <div>
            <div className="flex items-center justify-between gap-3">
              <p className="text-sm font-medium text-ink">Install command</p>
              <CopySkillText text={SKILL_INSTALL} label="Copy" />
            </div>
            <pre className="mt-2 whitespace-pre-wrap break-words rounded-control border border-line bg-paper px-3 py-2.5 font-mono text-[12px] leading-relaxed text-ink">
              {SKILL_INSTALL}
            </pre>
          </div>
          <div>
            <div className="flex items-center justify-between gap-3">
              <p className="text-sm font-medium text-ink">Or paste this into your agent</p>
              <CopySkillText text={SKILL_PROMPT} label="Copy" />
            </div>
            <pre className="mt-2 whitespace-pre-wrap break-words rounded-control border border-line bg-paper px-3 py-2.5 font-mono text-[12px] leading-relaxed text-ink">
              {SKILL_PROMPT}
            </pre>
          </div>
          <p className="text-sm text-ink-2">
            <a
              href={SKILL_GITHUB}
              target="_blank"
              rel="noreferrer"
              className="font-medium text-ink underline-offset-2 hover:underline"
            >
              View on GitHub
            </a>
            <span className="text-ink-3"> · </span>
            the command downloads it into the current folder; move it to your agent’s skills folder.
          </p>
        </div>

        <div className="min-w-0 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8">
          <p className="text-sm font-medium text-ink">What your agent reports</p>
          <p className="mt-1 text-[13px] text-ink-3">A parcel bot · 4 personas, 3 runs each</p>
          <div className="mt-5 overflow-x-auto">
            <table className="w-full min-w-[380px] text-left text-[13px]">
              <thead>
                <tr className="text-[12px] text-ink-3">
                  <th className="pb-2 pr-3 font-medium">Persona</th>
                  <th className="pb-2 pr-3 font-medium">Understanding</th>
                  <th className="pb-2 pr-3 font-medium">Only asked</th>
                  <th className="pb-2 font-medium">Same actions</th>
                </tr>
              </thead>
              <tbody>
                {SKILL_ROWS.map((r) => (
                  <tr key={r.persona} className="border-t border-line">
                    <td className="py-2 pr-3 text-ink">{r.persona}</td>
                    <td className="py-2 pr-3 tabular-nums text-ink">{r.understanding}</td>
                    <td className={`py-2 pr-3 font-medium ${r.onlyAsked === "PASS" ? "text-pass" : "text-fail"}`}>
                      {r.onlyAsked}
                    </td>
                    <td className={`py-2 font-medium ${r.same === "SAME" ? "text-pass" : "text-fail"}`}>{r.same}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <ul className="mt-5 space-y-2.5">
            {SKILL_ISSUES.map((i) => (
              <li key={i.text} className="flex items-start gap-2.5 text-[13px] leading-relaxed text-ink">
                <span
                  className={`mt-px shrink-0 rounded-control bg-paper-sunk px-1.5 py-px text-[11px] font-medium leading-[18px] ${i.severity === "high" ? "text-fail" : "text-ink-2"}`}
                >
                  {i.severity}
                </span>
                {i.text}
              </li>
            ))}
          </ul>
        </div>
      </div>
    </section>
  );
}

function Pricing() {
  return (
    <section className="py-20">
      <SectionHead
        id="pricing"
        title="Free while in early access."
        line="There are no plans yet. We’ll publish prices before anything costs money."
      />
      <div
        className="mt-12 rounded-card border border-line bg-card p-6 shadow-hairline sm:p-8"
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
            <TestABot className={`mt-8 ${buttonPrimary}`} />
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
    q: "What is Humbug?",
    a: "Humbug tests chatbots and LLM agents with simulated users. It analyses your bot, writes personas such as a 78-year-old who doesn’t know what a portal is, has each one talk to the bot several times, and scores every conversation: did the user get what they came for, did the bot get them unstuck, and did it do only what was asked.",
  },
  {
    q: "How is it different from scripted chatbot tests?",
    a: "A scripted test checks the answer to the line you expected. Humbug’s personas don’t stick to a script: they ramble, answer “nah, I’ve looked” instead of “no”, change their mind and ask what words mean. Each one talks to your bot several times, so you also see whether the bot acts the same way every time.",
  },
  {
    q: "What kind of bots can I test?",
    a: "Text chatbots and LLM agents you can reach over the network: your own HTTP endpoint, an OpenAI-style chat completions API, a bot that streams its answer, or a WebSocket bot. Bots behind an API key or a login work too. You show Humbug where the message goes and where the reply is. Voice bots aren’t supported yet.",
  },
  {
    q: "What does a round cost?",
    a: "Humbug runs on your own model key (Anthropic, OpenAI, Google or Groq), so a round costs the tokens it uses: well under a dollar on gpt-4.1-mini for three personas talking three times each, scoring included. A free Groq key is enough to try it.",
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
    q: "Can I run it without the platform?",
    a: "Yes. The same method is a free Agent Skill for Claude Code, Codex, Cursor, Gemini CLI and other coding agents, on any model provider. Your agent writes the personas, runs the conversations against your bot and reports the scores.",
  },
  {
    q: "What happens to my transcripts?",
    a: "They’re kept in your workspace so you can read every run. Deleting a project deletes its rounds and transcripts with it.",
  },
];

function Faq() {
  return (
    <section className="grid gap-10 py-20 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)] lg:gap-16">
      {/* Heading left, questions right: the section spans the width while
          the answers keep a readable line length. */}
      <div className="lg:sticky lg:top-24 lg:self-start">
        <SectionHead id="faq" title="Questions." line="The short answers." />
      </div>
      <div className="space-y-3">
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
        {[1, 3, 7, 10, 13].map((f, i) => (
          <PersonaFace key={f} persona={f} size={72} delay={i * 0.4} />
        ))}
      </div>
      <h2 className="mx-auto mt-8 max-w-2xl font-display text-3xl font-semibold tracking-tight sm:text-[40px] sm:leading-[1.1]">
        Let them talk to your bot first.
      </h2>
      <p className="mt-3 text-lg text-ink-2">Your first round takes a few minutes to set up.</p>
      <TestABot className={`mt-8 ${buttonPrimary}`} />
    </section>
  );
}

/** Signed-out: /sign-up. Signed-in: /dashboard (same label). */
function TestABot({ className }: { className: string }) {
  return (
    <Suspense
      fallback={
        <Link href="/sign-up" className={className}>
          Test a bot
        </Link>
      }
    >
      <Show when="signed-out">
        <Link href="/sign-up" className={className}>
          Test a bot
        </Link>
      </Show>
      <Show when="signed-in">
        <Link href="/dashboard" className={className}>
          Test a bot
        </Link>
      </Show>
    </Suspense>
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
  {
    title: "Legal",
    links: [
      { href: "/privacy", label: "Privacy" },
      { href: "/terms", label: "Terms" },
    ],
  },
];

export function SiteFooter() {
  return (
    <footer className="mx-auto w-full max-w-6xl px-6 pt-16 pb-10 text-sm">
      <div className="grid gap-10 sm:grid-cols-[1fr_auto_auto_auto] sm:gap-16">
        <div className="max-w-xs">
          <Link href="/" aria-label="Humbug home" className="text-ink">
            <Logo size={28} className="text-lg" />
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

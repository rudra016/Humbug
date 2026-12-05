import Link from "next/link";
import { Suspense } from "react";
import { Show } from "@clerk/nextjs";

// Placeholder landing. The real one shows a live transcript with a persona
// face speaking (plan.md section 3a), once packages/faces is extracted.
export default function Home() {
  return (
    <main className="mx-auto flex w-full max-w-5xl flex-1 flex-col px-6">
      <header className="flex h-16 items-center justify-between border-b border-line">
        <span className="font-display text-[17px] font-semibold tracking-tight">Humbug</span>
        <nav className="flex items-center gap-2 text-sm">
          <Suspense>
            <Show when="signed-out">
              <Link href="/sign-in" className="rounded-control px-3 py-1.5 text-ink-2 hover:text-ink">
                Sign in
              </Link>
            </Show>
          </Suspense>
          <Link
            href="/dashboard"
            className="rounded-control bg-ink px-3 py-1.5 font-medium text-paper hover:bg-ink/90"
          >
            Open dashboard
          </Link>
        </nav>
      </header>

      <section className="py-24 sm:py-32">
        <p className="rise font-mono text-xs uppercase tracking-[0.14em] text-accent" style={{ "--i": 0 } as React.CSSProperties}>
          Persona testing for chatbots and agents
        </p>
        <h1
          className="rise mt-4 max-w-3xl font-display text-4xl leading-[1.08] font-semibold tracking-tight sm:text-[56px]"
          style={{ "--i": 1 } as React.CSSProperties}
        >
          Your bot meets the awkward users before your customers do.
        </h1>
        <p className="rise mt-5 max-w-xl text-lg text-ink-2" style={{ "--i": 2 } as React.CSSProperties}>
          Simulated people who are impatient, vague or not technical talk to your bot three times
          each. You see what it understood, what it did without being asked, and whether it did the
          same thing every time.
        </p>
        <div className="rise mt-8 flex gap-3" style={{ "--i": 3 } as React.CSSProperties}>
          <Link
            href="/sign-up"
            className="rounded-control bg-accent px-4 py-2.5 text-sm font-medium text-accent-ink hover:bg-accent-hover"
          >
            Test a bot
          </Link>
        </div>
      </section>
    </main>
  );
}

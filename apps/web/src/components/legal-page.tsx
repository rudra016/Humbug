import type { ReactNode } from "react";
import { SiteFooter, SiteHeader } from "@/components/landing/landing";

/** Contact for privacy and terms questions (hb-155). */
export const LEGAL_EMAIL = "rudra619kumar@gmail.com";
/** Shown on both pages; bump it with any change to either. */
export const LEGAL_UPDATED = "8 December 2026";

/**
 * A legal page in the landing's frame: header, one readable column, footer.
 * Sections are plain <section>s with an h2; prose styles live here so the
 * page files stay content only.
 */
export function LegalPage({ title, intro, children }: { title: string; intro: ReactNode; children: ReactNode }) {
  return (
    <div className="flex flex-1 flex-col">
      <SiteHeader />
      <main className="mx-auto w-full max-w-6xl flex-1 px-6">
        <article className="max-w-2xl py-16 sm:py-20">
          <h1 className="font-display text-4xl font-semibold tracking-tight sm:text-5xl">{title}</h1>
          <p className="mt-3 text-sm text-ink-3">Last updated {LEGAL_UPDATED}</p>
          <div className="mt-8 text-lg text-ink-2">{intro}</div>
          <div className="mt-4">{children}</div>
        </article>
      </main>
      <SiteFooter />
    </div>
  );
}

export function LegalSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="mt-12">
      <h2 className="font-display text-2xl font-semibold tracking-tight text-ink">{title}</h2>
      <div className="mt-4 space-y-4 text-[16px] leading-relaxed text-ink-2 [&_a]:text-ink [&_a]:underline [&_a]:underline-offset-2 [&_a:hover]:text-accent [&_li]:pl-1 [&_strong]:font-medium [&_strong]:text-ink [&_ul]:list-disc [&_ul]:space-y-2 [&_ul]:pl-5">
        {children}
      </div>
    </section>
  );
}

export function Email() {
  return <a href={`mailto:${LEGAL_EMAIL}`}>{LEGAL_EMAIL}</a>;
}

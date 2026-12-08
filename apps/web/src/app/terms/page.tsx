import type { Metadata } from "next";
import Link from "next/link";
import { Email, LegalPage, LegalSection } from "@/components/legal-page";
import { REPO_URL, SITE_URL } from "@/lib/site";

export const metadata: Metadata = {
  title: "Terms of Service",
  description: "The terms for using the hosted Humbug service.",
  alternates: { canonical: `${SITE_URL}/terms` },
  openGraph: { title: "Terms of Service · Humbug", description: "The terms for using the hosted Humbug service.", url: `${SITE_URL}/terms` },
};

export default function TermsPage() {
  return (
    <LegalPage
      title="Terms of Service"
      intro={
        <p>
          These terms cover your use of the hosted Humbug service at humbug.rudrakumar.in, run by Rudra
          Kumar (“we”). By creating an account or using Humbug, you agree to them. If you use Humbug for a
          company, you confirm you can agree on its behalf.
        </p>
      }
    >
      <LegalSection title="The service">
        <p>
          Humbug has simulated customers talk to your chatbot, scores the conversations and reports what went
          wrong. It is in early access and free to use. Features may change as it grows. If we introduce paid
          plans, we will tell you first, and nothing you use will start costing money without your agreement.
        </p>
      </LegalSection>

      <LegalSection title="Your account">
        <ul>
          <li>You must be at least 18 and give accurate sign-up details.</li>
          <li>Keep your sign-in safe. You are responsible for what happens in your workspace.</li>
          <li>Tell us at <Email /> if you think someone else has access to your account.</li>
        </ul>
      </LegalSection>

      <LegalSection title="Only test bots you’re allowed to test">
        <p>
          Humbug sends many automated messages to the bot you point it at. Only test bots you own or have
          permission to test. You are responsible for the load this puts on your bot and for any costs it
          causes there or in services your bot calls.
        </p>
      </LegalSection>

      <LegalSection title="Model keys and costs">
        <p>
          Humbug runs on the AI model keys you save in Settings. Charges from those providers are between you
          and them. The costs Humbug shows are estimates, not invoices.
        </p>
      </LegalSection>

      <LegalSection title="Acceptable use">
        <p>Don’t use Humbug to:</p>
        <ul>
          <li>break the law or anyone’s rights;</li>
          <li>attack, overload or probe systems you don’t own or aren’t allowed to test;</li>
          <li>get into other people’s accounts or data;</li>
          <li>create content meant to harm people;</li>
          <li>get around limits, or resell the hosted service without our permission.</li>
        </ul>
      </LegalSection>

      <LegalSection title="Your content">
        <p>
          You own what you put into Humbug and the results it produces for you. You give us permission to
          store and process it only as needed to run the service for you, as described in the{" "}
          <Link href="/privacy">Privacy Policy</Link>. Make sure you have the right to use anything you upload.
        </p>
      </LegalSection>

      <LegalSection title="Results come from AI">
        <p>
          Personas, conversations, scores and verdicts are produced by AI models and can be wrong. Use your
          own judgement. A passing round doesn’t guarantee that your bot is safe, correct or compliant.
        </p>
      </LegalSection>

      <LegalSection title="Open source">
        <p>
          Humbug’s code is published on <a href={REPO_URL}>GitHub</a> under the licence in that repository.
          These terms cover the hosted service, not your use of the code.
        </p>
      </LegalSection>

      <LegalSection title="Availability">
        <p>
          We try to keep Humbug running, but it may sometimes be slow or unavailable, and we may change or
          end the service. If we decide to shut it down, we will give notice so you can save your results.
        </p>
      </LegalSection>

      <LegalSection title="Ending your use">
        <p>
          You can stop using Humbug at any time and ask us to delete your account. We may suspend or close
          accounts that break these terms or put the service or other people at risk.
        </p>
      </LegalSection>

      <LegalSection title="No warranty and limited liability">
        <p>
          Humbug is provided “as is”, without warranties of any kind, to the extent the law allows. We are not
          liable for indirect or consequential losses, such as lost profits or data. Our total liability for
          any claim is limited to the amount you paid us for Humbug in the 12 months before the claim. Nothing
          here limits liability that the law doesn’t allow us to limit.
        </p>
      </LegalSection>

      <LegalSection title="Indemnity">
        <p>
          If someone makes a claim against us because of how you used Humbug, such as testing a bot you
          weren’t allowed to test, you agree to cover our reasonable costs from that claim.
        </p>
      </LegalSection>

      <LegalSection title="Governing law">
        <p>These terms are governed by the laws of India, and the courts of India decide any disputes.</p>
      </LegalSection>

      <LegalSection title="Changes">
        <p>
          If we change these terms, we update the date at the top and, for significant changes, email you
          beforehand. Using Humbug after a change means you accept the new terms.
        </p>
      </LegalSection>

      <LegalSection title="Contact">
        <p>
          <Email />
        </p>
      </LegalSection>
    </LegalPage>
  );
}

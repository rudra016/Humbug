import type { Metadata } from "next";
import Link from "next/link";
import { Email, LegalPage, LegalSection } from "@/components/legal-page";
import { REPO_URL, SITE_URL } from "@/lib/site";

export const metadata: Metadata = {
  title: "Privacy Policy",
  description: "What Humbug collects, why, who processes it, and how to have it deleted.",
  alternates: { canonical: `${SITE_URL}/privacy` },
  openGraph: { title: "Privacy Policy · Humbug", description: "What Humbug collects, why, who processes it, and how to have it deleted.", url: `${SITE_URL}/privacy` },
};

export default function PrivacyPage() {
  return (
    <LegalPage
      title="Privacy Policy"
      intro={
        <p>
          Humbug tests chatbots by having simulated customers talk to them. This page explains what we
          collect when you use the hosted service at humbug.rudrakumar.in, what we do with it, and how to
          have it deleted.
        </p>
      }
    >
      <LegalSection title="Who we are">
        <p>
          Humbug is run by Rudra Kumar, an independent developer based in India. Questions and requests
          about your data go to <Email />. Humbug’s code is open source on{" "}
          <a href={REPO_URL}>GitHub</a>; if you run your own copy, this policy doesn’t apply to it.
        </p>
      </LegalSection>

      <LegalSection title="What we collect">
        <ul>
          <li>
            <strong>Your account.</strong> Your name, email address and profile picture, when you sign up
            with email or with Google. From Google we ask only for your basic profile and email address.
            Humbug never gets access to your Gmail, Drive, contacts or anything else in your Google account.
          </li>
          <li>
            <strong>What you put into Humbug.</strong> Workspace and project names, what you tell us about
            your bot (descriptions, system prompts or documents you paste), how to connect to it (address,
            headers, request format), personas, and the results of your tests: the conversations between
            personas and your bot, scores, issues and reports.
          </li>
          <li>
            <strong>Keys and credentials.</strong> The model provider API keys you save in Settings and any
            credentials your bot needs. These are encrypted before they are stored (AES-256-GCM), only ever
            shown back to you masked, and used only to run your tests.
          </li>
          <li>
            <strong>Usage records.</strong> For each model call Humbug makes for you: the provider, the
            model, the number of tokens and an estimated cost, so you can see what your tests spend.
          </li>
          <li>
            <strong>Technical logs.</strong> Our hosting providers record requests (IP address, page or API
            path, time, errors) to keep the service running and secure.
          </li>
        </ul>
        <p>
          We don’t use advertising or analytics trackers. The only cookies are the ones our sign-in provider,
          Clerk, needs to keep you signed in.
        </p>
      </LegalSection>

      <LegalSection title="How we use it">
        <ul>
          <li>To run the service: talk to your bot, score the conversations and show you the results.</li>
          <li>To keep accounts secure and stop abuse.</li>
          <li>To find and fix problems.</li>
          <li>To email you about your account or important changes to Humbug.</li>
        </ul>
        <p>
          We don’t sell your data, we don’t use it for advertising, and we don’t train AI models on it.
        </p>
      </LegalSection>

      <LegalSection title="Your bot and your model provider">
        <p>
          When you test a bot, Humbug sends messages to the bot address you set up. It also sends the bot’s
          profile, the personas and the conversations to the AI model provider whose key you saved
          (Anthropic, OpenAI, Google or Groq), so that it can play the personas and score the conversations.
          That provider processes the data under its own terms, on your account.
        </p>
        <p>
          Please don’t put real people’s personal data into project material or test conversations unless
          you are allowed to share it with those providers.
        </p>
      </LegalSection>

      <LegalSection title="Who else processes your data">
        <p>We use these services to run Humbug:</p>
        <ul>
          <li>
            <strong>Clerk</strong> for sign-in and accounts
          </li>
          <li>
            <strong>Vercel</strong> to host the website
          </li>
          <li>
            <strong>Render</strong> to run the API and background jobs
          </li>
          <li>
            <strong>Neon</strong> for the database
          </li>
          <li>
            <strong>Google</strong>, if you choose to sign in with Google
          </li>
        </ul>
        <p>
          Our servers and database run in Singapore. Some of these providers, Clerk among them, may process
          data in other countries, including the United States.
        </p>
      </LegalSection>

      <LegalSection title="When others can see your data">
        <ul>
          <li>Members of your workspace can see its projects, tests and results.</li>
          <li>
            If you create a share link for a report, anyone with the link can read that report and its
            conversations until you turn the link off.
          </li>
          <li>We will disclose data if the law requires it.</li>
        </ul>
      </LegalSection>

      <LegalSection title="How long we keep it">
        <p>
          We keep your data while your account and workspace exist. You can delete projects, saved keys and
          share links yourself at any time. To delete your account and everything in your workspace, email{" "}
          <Email />. We delete it within 30 days, and it leaves our backups within a further 30 days.
        </p>
      </LegalSection>

      <LegalSection title="Your rights">
        <p>
          You can ask us for a copy of your data, to correct it, or to delete it, and you can withdraw your
          consent at any time by deleting your account. These rights come from India’s Digital Personal Data
          Protection Act 2023, and from the GDPR if you are in the EU or UK. Email <Email /> and we will
          answer within 30 days.
        </p>
      </LegalSection>

      <LegalSection title="Security">
        <p>
          All traffic uses HTTPS, keys and credentials are encrypted when stored, and access to the
          production systems is limited to the person who runs Humbug. No system is perfectly secure; if
          something goes wrong that affects your data, we will tell you.
        </p>
      </LegalSection>

      <LegalSection title="Google user data">
        <p>
          Humbug’s use and transfer of information received from Google APIs adheres to the{" "}
          <a href="https://developers.google.com/terms/api-services-user-data-policy">
            Google API Services User Data Policy
          </a>
          , including the Limited Use requirements. We use your Google name, email address and picture only
          to create and identify your Humbug account.
        </p>
      </LegalSection>

      <LegalSection title="Children">
        <p>Humbug is a tool for people who build chatbots and isn’t meant for anyone under 18.</p>
      </LegalSection>

      <LegalSection title="Changes">
        <p>
          If we change this policy, we update the date at the top. For significant changes we will also email
          you. The <Link href="/terms">Terms of Service</Link> cover the rest of how Humbug works.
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

import type { Metadata } from "next";
import { Landing } from "@/components/landing/landing";
import { AUTHOR, REPO_URL, SITE_DESCRIPTION, SITE_NAME, SITE_TITLE, SITE_URL, SKILL_URL } from "@/lib/site";

export const metadata: Metadata = {
  title: { absolute: SITE_TITLE },
  description: SITE_DESCRIPTION,
  alternates: { canonical: "/" },
  openGraph: { title: SITE_TITLE, description: SITE_DESCRIPTION, url: "/" },
  twitter: { card: "summary_large_image", title: SITE_TITLE, description: SITE_DESCRIPTION },
};

// Structured data (hb-148): what Humbug is, who makes it and where its code
// lives, so search and answer engines describe it the same way.
const jsonLd = {
  "@context": "https://schema.org",
  "@graph": [
    {
      "@type": "WebSite",
      "@id": `${SITE_URL}/#website`,
      url: SITE_URL,
      name: SITE_NAME,
      description: SITE_DESCRIPTION,
      inLanguage: "en",
      publisher: { "@id": `${SITE_URL}/#author` },
    },
    {
      "@type": "WebApplication",
      "@id": `${SITE_URL}/#app`,
      name: SITE_NAME,
      url: SITE_URL,
      description:
        "Humbug tests chatbots and LLM agents with simulated users. It analyses the bot, writes personas, has each one talk to the bot several times, and scores every conversation: did the user get what they came for, did the bot get them unstuck when they were lost, and did it do only what was asked.",
      applicationCategory: "DeveloperApplication",
      operatingSystem: "Web",
      isAccessibleForFree: true,
      offers: { "@type": "Offer", price: "0", priceCurrency: "USD" },
      featureList: [
        "Persona generation from an analysis of your bot",
        "Multi-turn simulated conversations, repeated per persona",
        "Scores for outcome, recovery, unasked actions and consistency",
        "Before and after comparison of rounds",
        "HTTP, chat completions, streaming and WebSocket bots",
        "Bots behind an API key or a login",
        "Shareable read-only reports",
      ],
      codeRepository: REPO_URL,
      creator: { "@id": `${SITE_URL}/#author` },
      sameAs: [REPO_URL],
    },
    {
      "@type": "SoftwareSourceCode",
      name: "persona-testing skill",
      description: "Humbug's persona testing method as an Agent Skill for any coding agent and any model provider.",
      codeRepository: SKILL_URL,
      programmingLanguage: "Markdown",
      author: { "@id": `${SITE_URL}/#author` },
    },
    {
      "@type": "Person",
      "@id": `${SITE_URL}/#author`,
      name: AUTHOR.name,
      url: AUTHOR.url,
      sameAs: [AUTHOR.github],
    },
  ],
};

export default function Home() {
  return (
    <>
      <script
        type="application/ld+json"
        // JSON.stringify of our own constants; "<" escaped so it can't close the tag.
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd).replace(/</g, "\\u003c") }}
      />
      <Landing />
    </>
  );
}

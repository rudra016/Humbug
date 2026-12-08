/**
 * The site's public identity, for metadata, structured data and OG images
 * (hb-148). NEXT_PUBLIC_SITE_URL overrides the address, for previews.
 */
export const SITE_URL = (process.env.NEXT_PUBLIC_SITE_URL || "https://humbug.rudrakumar.in").replace(/\/+$/, "");
export const SITE_NAME = "Humbug";
/** 30 to 60 characters, the primary phrase first. */
export const SITE_TITLE = "Humbug: test your chatbot with simulated users";
/** 120 to 160 characters, not a restatement of the title. */
export const SITE_DESCRIPTION =
  "Simulated customers talk to your chatbot or LLM agent several times each. See who left helped, who got stuck, and what it did that nobody asked for.";
export const HEADLINE = "Find out who your chatbot leaves behind.";
export const REPO_URL = "https://github.com/rudra016/Humbug";
export const SKILL_URL = `${REPO_URL}/tree/main/skills/persona-testing`;
export const AUTHOR = { name: "Rudra Kumar", url: "https://rudrakumar.in", github: "https://github.com/rudra016" };

import type { MetadataRoute } from "next";
import { SITE_URL } from "@/lib/site";

// Crawlers, search and AI search alike, may read the public pages (hb-148).
// The app and dev previews are blocked. Sign-in and shared reports stay
// crawlable but carry noindex: link-preview bots must reach a shared report's
// share image, and a blocked page's noindex is never seen.
export default function robots(): MetadataRoute.Robots {
  return {
    rules: [{ userAgent: "*", allow: "/", disallow: ["/dashboard", "/dev/"] }],
    sitemap: `${SITE_URL}/sitemap.xml`,
    host: SITE_URL,
  };
}

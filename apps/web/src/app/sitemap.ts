import type { MetadataRoute } from "next";
import { SITE_URL } from "@/lib/site";

// The landing page is the only public, indexable page (hb-148).
export default function sitemap(): MetadataRoute.Sitemap {
  return [{ url: SITE_URL, changeFrequency: "weekly", priority: 1 }];
}

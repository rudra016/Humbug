import type { Metadata } from "next";

// Design previews: never indexed (hb-148).
export const metadata: Metadata = { robots: { index: false, follow: false } };

export default function DevLayout({ children }: { children: React.ReactNode }) {
  return children;
}

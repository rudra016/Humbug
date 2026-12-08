import { Suspense } from "react";
import Link from "next/link";
import { Logo } from "@/components/logo";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";
import { Settings } from "lucide-react";
import type { Metadata } from "next";

// The app is private: never in search results (hb-148).
export const metadata: Metadata = { title: "Dashboard", robots: { index: false, follow: false } };

export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="border-b border-line bg-paper">
        <div className="mx-auto flex h-14 w-full max-w-7xl items-center gap-4 px-6">
          <Link href="/" aria-label="Humbug home" className="flex items-center">
            <Logo size={24} className="text-[15px]" />
          </Link>
          <span className="text-line-strong">/</span>
          <Suspense fallback={<div className="h-8 w-40 rounded-control bg-paper-sunk" aria-hidden />}>
            <OrganizationSwitcher hidePersonal afterSelectOrganizationUrl="/dashboard" />
          </Suspense>
          <div className="ml-auto flex items-center gap-4">
            <Link
              href="/dashboard/settings"
              aria-label="Settings"
              title="Settings"
              className="inline-flex items-center justify-center text-ink-2 hover:text-ink"
            >
              <Settings className="size-4 shrink-0" aria-hidden />
            </Link>
            <Suspense fallback={<div className="size-7 rounded-full bg-paper-sunk" aria-hidden />}>
              <UserButton />
            </Suspense>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-7xl flex-1 px-6 py-10">{children}</main>
    </div>
  );
}

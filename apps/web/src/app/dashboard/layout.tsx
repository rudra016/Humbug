import { Suspense } from "react";
import Link from "next/link";
import { Logo } from "@/components/logo";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";
import { CircleDot, Settings } from "lucide-react";
import { NavIcon } from "@/components/nav-icon";
import { REPO_URL } from "@/lib/site";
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
          <div className="ml-auto flex items-center gap-2">
            <NavIcon href={`${REPO_URL}/issues`} label="Report an issue or ask for a feature">
              <CircleDot className="size-4 shrink-0" aria-hidden />
            </NavIcon>
            <NavIcon href="/dashboard/settings" label="Settings">
              <Settings className="size-4 shrink-0" aria-hidden />
            </NavIcon>
            <Suspense fallback={<div className="ml-2 size-7 rounded-full bg-paper-sunk" aria-hidden />}>
              <span className="ml-2 inline-flex">
                <UserButton />
              </span>
            </Suspense>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-7xl flex-1 px-6 py-10">{children}</main>
    </div>
  );
}

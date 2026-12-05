import { Suspense } from "react";
import Link from "next/link";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";
import { Settings } from "lucide-react";

export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="border-b border-line bg-paper">
        <div className="mx-auto flex h-14 w-full max-w-7xl items-center gap-4 px-6">
          <Link href="/" className="font-display text-[15px] font-semibold tracking-tight">
            Humbug
          </Link>
          <span className="text-line-strong">/</span>
          <Suspense fallback={<div className="h-8 w-40 rounded-control bg-paper-sunk" aria-hidden />}>
            <OrganizationSwitcher hidePersonal afterSelectOrganizationUrl="/dashboard" />
          </Suspense>
          <div className="ml-auto flex items-center gap-4">
            <Link
              href="/dashboard/settings"
              className="inline-flex items-center gap-1.5 text-sm text-ink-2 underline-offset-2 hover:text-ink hover:underline"
            >
              <Settings className="size-4 shrink-0" aria-hidden />
              Settings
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

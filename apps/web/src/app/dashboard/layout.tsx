import { Suspense } from "react";
import Link from "next/link";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";
import { paperAppearance } from "@/lib/clerk-appearance";

export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="border-b border-line bg-paper">
        <div className="mx-auto flex h-14 w-full max-w-6xl items-center gap-4 px-6">
          <Link href="/" className="font-display text-[15px] font-semibold tracking-tight">
            Humbug
          </Link>
          <span className="text-line-strong">/</span>
          <Suspense fallback={<div className="h-8 w-40 rounded-control bg-paper-sunk" aria-hidden />}>
            <OrganizationSwitcher
              hidePersonal
              afterSelectOrganizationUrl="/dashboard"
              appearance={paperAppearance}
            />
          </Suspense>
          <div className="ml-auto">
            <Suspense fallback={<div className="size-7 rounded-full bg-paper-sunk" aria-hidden />}>
              <UserButton appearance={paperAppearance} />
            </Suspense>
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl flex-1 px-6 py-10">{children}</main>
    </div>
  );
}

import Link from "next/link";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";

export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <div className="flex flex-1 flex-col">
      <header className="border-b border-line bg-paper">
        <div className="mx-auto flex h-14 w-full max-w-6xl items-center gap-4 px-6">
          <Link href="/" className="font-display text-[15px] font-semibold tracking-tight">
            Humbug
          </Link>
          <span className="text-line-strong">/</span>
          <OrganizationSwitcher hidePersonal afterSelectOrganizationUrl="/dashboard" />
          <div className="ml-auto">
            <UserButton />
          </div>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl flex-1 px-6 py-10">{children}</main>
    </div>
  );
}

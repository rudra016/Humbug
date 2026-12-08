import { Suspense } from "react";
import Link from "next/link";
import { Logo } from "@/components/logo";
import { SignIn } from "@clerk/nextjs";
import type { Metadata } from "next";

export const metadata: Metadata = { title: "Sign in", robots: { index: false, follow: true } };

export default function SignInPage() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center px-6 py-16">
      <Link href="/" aria-label="Humbug home" className="mb-8 text-ink">
        <Logo size={44} className="gap-3 text-3xl" />
      </Link>
      <Suspense fallback={<div className="h-80 w-full max-w-sm rounded-card bg-card" aria-hidden />}>
        <SignIn fallbackRedirectUrl="/dashboard" />
      </Suspense>
    </main>
  );
}

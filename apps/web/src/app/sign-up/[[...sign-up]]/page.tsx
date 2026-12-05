import { Suspense } from "react";
import Link from "next/link";
import { SignUp } from "@clerk/nextjs";

export default function SignUpPage() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center px-6 py-16">
      <Link
        href="/"
        className="mb-8 font-display text-3xl font-semibold tracking-tight text-ink"
      >
        Humbug
      </Link>
      <Suspense fallback={<div className="h-80 w-full max-w-sm rounded-card bg-card" aria-hidden />}>
        <SignUp />
      </Suspense>
    </main>
  );
}

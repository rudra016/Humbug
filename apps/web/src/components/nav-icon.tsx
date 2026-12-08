import Link from "next/link";
import type { ReactNode } from "react";

/**
 * An icon link in the app header with a small tooltip below it, shown on
 * hover and keyboard focus (hb-157). External links open in a new tab.
 */
export function NavIcon({ href, label, children }: { href: string; label: string; children: ReactNode }) {
  const external = href.startsWith("http");
  const className =
    "peer inline-flex size-8 items-center justify-center rounded-control text-ink-2 hover:bg-paper-sunk hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent";
  return (
    <span className="relative inline-flex">
      {external ? (
        <a href={href} target="_blank" rel="noreferrer" aria-label={label} className={className}>
          {children}
        </a>
      ) : (
        <Link href={href} aria-label={label} className={className}>
          {children}
        </Link>
      )}
      <span
        role="tooltip"
        className="pointer-events-none absolute top-full right-0 z-20 mt-1.5 whitespace-nowrap rounded-control bg-ink px-2 py-1 text-[12px] text-paper opacity-0 transition-opacity delay-150 peer-hover:opacity-100 peer-focus-visible:opacity-100"
      >
        {label}
      </span>
    </span>
  );
}

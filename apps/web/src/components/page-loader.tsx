import { BotFace } from "@humbug/faces";

/**
 * Shown while a page's data loads: the bot "typing". The bot face beside
 * three dots in a small card, centred in the space the page will fill, with
 * no visible text (label is for screen readers). Server-safe and CSS only.
 * It fades in after 150 ms so fast loads never flash it, and the dots hold
 * still under reduced motion. Styles: .page-loader in globals.css.
 */
export function PageLoader({ label }: { label: string }) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="page-loader flex min-h-[50vh] w-full items-center justify-center gap-3"
    >
      <span className="sr-only">{label}</span>
      <BotFace size={40} aria-label="" />
      <span
        className="typing-dots rounded-card border border-line bg-card px-3.5 py-3 shadow-hairline"
        aria-hidden
      >
        <span />
        <span />
        <span />
      </span>
    </div>
  );
}

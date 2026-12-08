import { BotFace } from "@humbug/faces";

/**
 * Shown while a page's data loads: the bot "typing", in the transcript's own
 * row layout. The face, the label where a speaker's name goes, and the dots
 * in a small card like a message being written. Server-safe and CSS only.
 * It fades in after 150 ms so fast loads never flash it, and the dots hold
 * still under reduced motion. Styles: .page-loader in globals.css.
 */
export function PageLoader({ label }: { label: string }) {
  return (
    <div role="status" aria-live="polite" className="page-loader flex gap-3 py-8">
      <div className="shrink-0 pt-0.5">
        <BotFace size={40} aria-label="" />
      </div>
      <div className="min-w-0">
        <p className="text-[12px] font-medium text-ink-3">{label}</p>
        <span
          className="typing-dots mt-1.5 rounded-card border border-line bg-card px-3.5 py-3 shadow-hairline"
          aria-hidden
        >
          <span />
          <span />
          <span />
        </span>
      </div>
    </div>
  );
}

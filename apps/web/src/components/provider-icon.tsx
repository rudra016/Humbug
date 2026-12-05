import { Bot, Sparkles, Wand2, type LucideProps } from "lucide-react";
import type { ProviderId } from "@/lib/api-types";

/** Neutral marks per provider — no brand colours. */
export function ProviderIcon({
  provider,
  className,
  ...props
}: { provider: string } & LucideProps) {
  const cls = className ?? "size-4 shrink-0 text-ink-2";
  switch (provider as ProviderId) {
    case "anthropic":
      return <Sparkles className={cls} aria-hidden {...props} />;
    case "openai":
      return <Bot className={cls} aria-hidden {...props} />;
    case "gemini":
      return <Wand2 className={cls} aria-hidden {...props} />;
    default:
      return <Bot className={cls} aria-hidden {...props} />;
  }
}

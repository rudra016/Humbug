import type { IconBaseProps } from "react-icons";
import { RiOpenaiFill } from "react-icons/ri";
import { SiAnthropic, SiGooglegemini } from "react-icons/si";
import { Zap } from "lucide-react";
import type { ProviderId } from "@/lib/api-types";

/** Brand marks per provider (currentColor — inherits text colour). */
export function ProviderIcon({
  provider,
  className,
  ...props
}: { provider: string } & IconBaseProps) {
  const cls = className ?? "size-4 shrink-0 text-ink-2";
  switch (provider as ProviderId) {
    case "anthropic":
      return <SiAnthropic className={cls} aria-hidden {...props} />;
    case "openai":
      return <RiOpenaiFill className={cls} aria-hidden {...props} />;
    case "gemini":
      return <SiGooglegemini className={cls} aria-hidden {...props} />;
    case "groq":
      // No brand glyph in react-icons yet; Zap matches Groq's speed pitch.
      return <Zap className={cls} aria-hidden strokeWidth={2.25} />;
    default:
      return <RiOpenaiFill className={cls} aria-hidden {...props} />;
  }
}

import type { CreateOrganizationProps } from "@clerk/shared/types";

type Appearance = NonNullable<CreateOrganizationProps["appearance"]>;

/**
 * Clerk appearance for plan.md §3a: warm paper, ink, burnt-orange accent,
 * 6px control radius, Hanken Grotesk body / Bricolage Grotesque display.
 */
export const paperAppearance = {
  variables: {
    colorPrimary: "#d9480f",
    colorBackground: "#fbf9f4",
    colorNeutral: "#1c1a18",
    colorDanger: "#b5443a",
    borderRadius: "0.375rem",
    fontFamily: "var(--font-hanken), system-ui, sans-serif",
    fontFamilyButtons: "var(--font-hanken), system-ui, sans-serif",
  },
  elements: {
    rootBox: "w-full font-sans",
    cardBox: "w-full shadow-none",
    card: "border border-[rgb(28_26_24_/_0.10)] bg-[#fbf9f4] shadow-none",
    headerTitle: "font-display font-semibold tracking-tight text-[#1c1a18]",
    headerSubtitle: "font-sans text-[#57504a]",
    socialButtonsBlockButton:
      "border border-[rgb(28_26_24_/_0.10)] bg-[#f6f3ec] text-[#1c1a18] shadow-none hover:bg-[#efeae0]",
    formFieldInput:
      "rounded-[6px] border-[rgb(28_26_24_/_0.10)] bg-[#f6f3ec] text-[#1c1a18]",
    formButtonPrimary:
      "bg-[#d9480f] hover:bg-[#c03f0c] text-[#fff8f2] shadow-none rounded-[6px]",
    footerActionLink: "text-[#d9480f] hover:text-[#c03f0c]",
    userButtonPopoverCard: "border border-[rgb(28_26_24_/_0.10)] shadow-none",
    organizationSwitcherTrigger:
      "rounded-[6px] border border-[rgb(28_26_24_/_0.10)] bg-[#fbf9f4] text-[#1c1a18] shadow-none hover:bg-[#efeae0]",
    organizationPreviewMainIdentifier: "font-sans text-[#1c1a18]",
  },
} satisfies Appearance;

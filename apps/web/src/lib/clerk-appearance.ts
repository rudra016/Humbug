import type { CreateOrganizationProps } from "@clerk/shared/types";

type Appearance = NonNullable<CreateOrganizationProps["appearance"]>;

/** Light paper tokens for Clerk components (plan.md §3a). Full restyle is hb-5. */
export const paperAppearance = {
  variables: {
    colorPrimary: "#d9480f",
    colorBackground: "#fbf9f4",
    colorNeutral: "#1c1a18",
    colorDanger: "#b5443a",
    borderRadius: "0.375rem",
  },
  elements: {
    rootBox: "w-full",
    cardBox: "w-full shadow-none",
    card: "border border-[rgb(28_26_24_/_0.10)] bg-[#fbf9f4] shadow-none",
    headerTitle: "font-semibold tracking-tight text-[#1c1a18]",
    headerSubtitle: "text-[#57504a]",
    formButtonPrimary:
      "bg-[#d9480f] hover:bg-[#c03f0c] text-[#fff8f2] shadow-none",
    footerActionLink: "text-[#d9480f] hover:text-[#c03f0c]",
  },
} satisfies Appearance;

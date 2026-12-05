import type { Metadata } from "next";
import { Landing } from "@/components/landing/landing";

export const metadata: Metadata = {
  title: "Humbug · Find out who your chatbot leaves behind",
  description:
    "Simulated people talk to your chatbot three times each. See who left helped, who got stuck, and what the bot did that nobody asked for.",
};

export default function Home() {
  return <Landing />;
}

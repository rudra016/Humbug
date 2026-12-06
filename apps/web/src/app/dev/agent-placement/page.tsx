"use client";

import { useState } from "react";

/**
 * HB-101: two live layouts for where Agent access lives. Owner picks one;
 * the product uses Coding agent in the sidebar (A) until told otherwise.
 */
export default function DevAgentPlacementPage() {
  const [pick, setPick] = useState<"a" | "b">("a");

  return (
    <main className="mx-auto max-w-5xl px-5 py-8 pb-16">
      <h1 className="font-display text-3xl font-semibold tracking-tight">
        Agent access placement
      </h1>
      <p className="mt-2 max-w-2xl text-sm text-ink-2">
        Compare two homes for tokens, the daily cap and MCP setup. Bot stays a short
        setup step either way. Say which to keep.
      </p>

      <div className="mt-6 flex flex-wrap gap-2">
        <PickButton
          active={pick === "a"}
          onClick={() => setPick("a")}
          label="A · Sidebar after Issues"
        />
        <PickButton
          active={pick === "b"}
          onClick={() => setPick("b")}
          label="B · Project settings panel"
        />
      </div>

      <div className="mt-8 rounded-card border border-line bg-card p-5 shadow-hairline">
        {pick === "a" ? <VariantA /> : <VariantB />}
      </div>
    </main>
  );
}

function PickButton({
  active,
  onClick,
  label,
}: {
  active: boolean;
  onClick: () => void;
  label: string;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`rounded-control px-3.5 py-2 text-sm font-medium ${
        active
          ? "bg-accent text-accent-ink"
          : "border border-line bg-card text-ink hover:bg-paper-sunk"
      }`}
    >
      {label}
    </button>
  );
}

function VariantA() {
  const items = [
    "Bot",
    "Bot analysis",
    "Personas",
    "Rounds",
    "Issues",
    "Coding agent",
  ];
  return (
    <div>
      <p className="text-[15px] font-medium text-ink">A · Nav item after Issues</p>
      <p className="mt-1 text-sm text-ink-2">
        Same rhythm as Issues. Used when you already have something for the agent to
        fix. Shipped in the app as the current pick.
      </p>
      <div className="mt-6 grid gap-6 lg:grid-cols-[11rem_minmax(0,1fr)]">
        <ul className="space-y-0.5 text-sm">
          {items.map((label) => (
            <li
              key={label}
              className={`rounded-control px-2.5 py-2 ${
                label === "Coding agent"
                  ? "bg-paper-sunk font-medium text-ink"
                  : "text-ink-2"
              }`}
            >
              {label}
              {label === "Coding agent" ? (
                <span className="ml-2 text-[12px] font-normal text-ink-3">Tokens</span>
              ) : null}
            </li>
          ))}
        </ul>
        <div className="rounded-control border border-dashed border-line px-4 py-6">
          <p className="font-display text-xl font-semibold tracking-tight">Coding agent</p>
          <p className="mt-2 text-sm text-ink-2">
            Daily cap · API tokens · MCP setup (Claude Code / Cursor)
          </p>
        </div>
      </div>
    </div>
  );
}

function VariantB() {
  return (
    <div>
      <p className="text-[15px] font-medium text-ink">B · Project settings area</p>
      <p className="mt-1 text-sm text-ink-2">
        Off the setup path. Open from the project header (next to Edit), so Bot stays
        only connection + prompt.
      </p>
      <div className="mt-6 space-y-4">
        <div className="flex items-start justify-between gap-4">
          <div>
            <p className="font-display text-2xl font-semibold tracking-tight">
              Support Bot
            </p>
            <p className="mt-1 font-mono text-[13px] text-ink-3">support-bot</p>
          </div>
          <div className="flex gap-1 text-sm">
            <span className="rounded-control px-2.5 py-1.5 text-ink-2">Edit</span>
            <span className="rounded-control bg-paper-sunk px-2.5 py-1.5 font-medium text-ink">
              Agent access
            </span>
          </div>
        </div>
        <div className="grid gap-6 lg:grid-cols-[11rem_minmax(0,1fr)]">
          <ul className="space-y-0.5 text-sm text-ink-2">
            {["Bot", "Bot analysis", "Personas", "Rounds", "Issues"].map((label) => (
              <li key={label} className="rounded-control px-2.5 py-2">
                {label}
              </li>
            ))}
          </ul>
          <div className="rounded-control border border-dashed border-line px-4 py-6">
            <p className="text-[15px] font-medium text-ink">Agent access</p>
            <p className="mt-2 text-sm text-ink-2">
              Overlay or page: daily cap · tokens · MCP setup
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

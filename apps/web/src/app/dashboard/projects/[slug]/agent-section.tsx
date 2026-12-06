"use client";

import type { AgentCap, ProjectToken } from "@/lib/token-types";
import { AgentAccess } from "./agent-access";

/** Coding agent: tokens, daily cap, MCP setup (after Issues in the sidebar). */
export function AgentSection({
  slug,
  canManage,
  tokens,
  agentCap,
  tokensError,
}: {
  slug: string;
  canManage: boolean;
  tokens: ProjectToken[];
  agentCap: AgentCap | null;
  tokensError?: string;
}) {
  return (
    <section>
      <h2 className="font-display text-xl font-semibold tracking-tight">
        Coding agent
      </h2>
      <p className="mt-2 text-sm text-ink-2">
        Tokens and the daily recheck cap for Claude Code or Cursor. Use after a round
        has issues to fix.
      </p>
      <AgentAccess
        slug={slug}
        canManage={canManage}
        initialTokens={tokens}
        initialCap={agentCap}
        loadError={tokensError}
        embedded
      />
    </section>
  );
}

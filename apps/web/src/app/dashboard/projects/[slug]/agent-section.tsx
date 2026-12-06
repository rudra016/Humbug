"use client";

import type { AgentCap, ProjectToken } from "@/lib/token-types";
import { AgentAccess } from "./agent-access";

/** Coding agent: tokens, MCP setup, then the daily cap (after Issues). */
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
      <p className="mt-2 max-w-xl text-sm text-ink-2">
        Hand a round’s issues to Claude Code or Cursor: it reads the brief, edits the
        bot, and starts a recheck here. Set up once, then use “Copy for your agent”
        on a round.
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

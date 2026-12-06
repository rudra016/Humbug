/** docs/api.md API tokens and the agent cap. */

export type ProjectToken = {
  id: string;
  name: string;
  prefix: string;
  created_by: string | null;
  created_at: string;
  last_used_at: string | null;
};

export type AgentCap = {
  daily_usd: number;
  spent_today_usd: number;
  estimate_usd?: number;
};

export type TokenList = {
  tokens: ProjectToken[];
  cap: AgentCap;
};

export type CreateTokenResponse = {
  token: ProjectToken;
  secret: string;
};

export type AgentCapResponse = {
  cap: AgentCap;
};

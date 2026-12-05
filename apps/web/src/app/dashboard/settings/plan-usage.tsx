import Link from "next/link";
import { ProviderIcon } from "@/components/provider-icon";
import {
  PROVIDERS,
  type ProviderId,
  type UsageSummary,
} from "@/lib/api-types";

export function PlanUsagePanel({ usage }: { usage: UsageSummary }) {
  const { plan, allowance, sources } = usage;
  const cap = Math.max(0, allowance.cap);
  const used = Math.max(0, allowance.used);
  const ratio = cap > 0 ? Math.min(1, used / cap) : 0;
  const exhausted = cap > 0 ? used >= cap : cap === 0;
  const planLabel = plan ? plan.charAt(0).toUpperCase() + plan.slice(1) : "None";

  return (
    <section className="space-y-6" aria-label="Plan and usage">
      <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
        <h2 className="text-[15px] font-medium text-ink">Plan</h2>
        <p className="mt-1 text-sm text-ink-2">
          <span className="font-medium text-ink">{planLabel}</span>
          {cap > 0 ? (
            <>
              {" "}
              · platform-key allowance this month
            </>
          ) : (
            <> · no platform-key allowance</>
          )}
        </p>

        {cap > 0 ? (
          <div className="mt-4">
            <div className="flex items-baseline justify-between gap-3 text-sm">
              <span className="tabular-nums text-ink">
                {formatTokens(used)}
                <span className="text-ink-3"> / {formatTokens(cap)}</span>
              </span>
              <span className="text-[12px] tabular-nums text-ink-3">
                {Math.round(ratio * 100)}%
              </span>
            </div>
            <div
              className="mt-2 h-2 overflow-hidden rounded-control bg-paper-sunk"
              role="meter"
              aria-valuemin={0}
              aria-valuemax={cap}
              aria-valuenow={used}
              aria-label="Platform key tokens used this month"
            >
              <div
                className={`h-full rounded-control ${exhausted ? "bg-fail" : "bg-accent"}`}
                style={{ width: `${Math.max(ratio * 100, used > 0 ? 2 : 0)}%` }}
              />
            </div>
            <p className="mt-2 text-[12px] text-ink-3">
              Counts tokens on the platform’s keys only. Your own keys are uncapped.
            </p>
          </div>
        ) : null}
      </div>

      <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
        <h2 className="text-[15px] font-medium text-ink">Keys in use</h2>
        <p className="mt-1 text-sm text-ink-2">
          Which key each provider would use for the next call.
        </p>
        <ul className="mt-4 space-y-3">
          {PROVIDERS.map(({ id, label }) => {
            const source = sources[id] ?? null;
            return (
              <li key={id} className="flex items-start gap-2.5 text-sm">
                <ProviderIcon provider={id} className="mt-0.5 size-4 shrink-0 text-ink-2" />
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-baseline gap-x-2">
                    <span className="font-medium text-ink">{label}</span>
                    <SourceLabel source={source} />
                  </div>
                  {source == null && exhausted ? (
                    <p className="mt-0.5 text-[12px] text-ink-3">
                      Allowance used.{" "}
                      <Link
                        href="#provider-keys"
                        className="underline-offset-2 hover:underline"
                      >
                        Add your own key
                      </Link>{" "}
                      to keep running.
                    </p>
                  ) : null}
                  {source == null && !exhausted ? (
                    <p className="mt-0.5 text-[12px] text-ink-3">
                      No workspace or platform key available.
                    </p>
                  ) : null}
                </div>
              </li>
            );
          })}
        </ul>
      </div>

      <UsageTable usage={usage} />
    </section>
  );
}

function SourceLabel({ source }: { source: string | null }) {
  if (source === "workspace") {
    return <span className="text-pass">Workspace key</span>;
  }
  if (source === "platform") {
    return <span className="text-ink-2">Platform key</span>;
  }
  return <span className="text-ink-3">None</span>;
}

function UsageTable({ usage }: { usage: UsageSummary }) {
  const rows = [...usage.usage].sort((a, b) => {
    const pa = providerOrder(a.provider) - providerOrder(b.provider);
    if (pa !== 0) return pa;
    return a.key_source.localeCompare(b.key_source);
  });

  return (
    <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
      <h2 className="text-[15px] font-medium text-ink">This month</h2>
      <p className="mt-1 text-sm text-ink-2">Model calls by provider and key source (UTC month).</p>

      {rows.length === 0 ? (
        <p className="mt-4 text-sm text-ink-3">No model calls yet this month.</p>
      ) : (
        <div className="mt-4 overflow-x-auto">
          <table className="w-full min-w-[20rem] text-left text-sm">
            <thead className="text-[12px] text-ink-3">
              <tr>
                <th className="pb-2 pr-3 font-medium">Provider</th>
                <th className="pb-2 pr-3 font-medium">Key</th>
                <th className="pb-2 pr-3 font-medium">Calls</th>
                <th className="pb-2 font-medium">Tokens</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr
                  key={`${row.provider}-${row.key_source}`}
                  className="border-t border-line/70"
                >
                  <td className="py-2 pr-3">
                    <span className="inline-flex items-center gap-1.5">
                      <ProviderIcon
                        provider={row.provider}
                        className="size-3.5 shrink-0 text-ink-2"
                      />
                      {providerLabel(row.provider)}
                    </span>
                  </td>
                  <td className="py-2 pr-3 text-ink-2">
                    {row.key_source === "workspace"
                      ? "Workspace"
                      : row.key_source === "platform"
                        ? "Platform"
                        : row.key_source}
                  </td>
                  <td className="py-2 pr-3 tabular-nums text-ink-2">{row.calls}</td>
                  <td className="py-2 tabular-nums text-ink-2">
                    {formatTokens(row.input_tokens + row.output_tokens)}
                    <span className="ml-1 text-[11px] text-ink-3">
                      ({formatTokens(row.input_tokens)} in · {formatTokens(row.output_tokens)}{" "}
                      out)
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function providerLabel(id: string): string {
  return PROVIDERS.find((p) => p.id === id)?.label ?? id;
}

function providerOrder(id: string): number {
  const i = PROVIDERS.findIndex((p) => p.id === (id as ProviderId));
  return i >= 0 ? i : 99;
}

function formatTokens(n: number): string {
  return new Intl.NumberFormat("en-US").format(Math.round(n));
}

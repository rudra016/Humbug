import { Suspense } from "react";
import { BackLink } from "@/components/back-link";
import {
  apiGet,
  type Me,
  type ProviderKeyList,
  type UsageSummary,
} from "@/lib/api";
import { PlanUsagePanel } from "./plan-usage";
import { ProviderKeysPanel } from "./provider-keys";

export default function SettingsPage() {
  return (
    <Suspense fallback={<SettingsSkeleton />}>
      <SettingsBody />
    </Suspense>
  );
}

async function SettingsBody() {
  const me = await apiGet<Me>("/v1/me");

  if (!me.ok) {
    return (
      <>
        <ProjectsBack />
        <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Settings</h1>
        <p className="mt-2 text-sm text-fail" role="alert">
          {me.error || "Couldn’t reach the API."}
        </p>
      </>
    );
  }

  if (!me.data.workspace) {
    return (
      <>
        <ProjectsBack />
        <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Settings</h1>
        <p className="mt-2 max-w-xl text-ink-2">
          Choose a workspace before managing provider keys.
        </p>
      </>
    );
  }

  const role = me.data.workspace.role;
  const canManage = role === "owner" || role === "admin";
  const [keysRes, usageRes] = await Promise.all([
    apiGet<ProviderKeyList>("/v1/provider-keys"),
    apiGet<UsageSummary>("/v1/usage"),
  ]);

  const hasPlatformKeys =
    usageRes.ok && (usageRes.data.platform_providers?.length ?? 0) > 0;

  return (
    <>
      <ProjectsBack />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Settings</h1>
      <p className="mt-2 max-w-2xl text-sm text-ink-2">
        Keys are encrypted and only used to run your rounds. Humbug uses the best one you
        add: Anthropic, then OpenAI, then Google, then Groq.
        {hasPlatformKeys
          ? " Without your own key, a provider may run on the platform’s key within your plan’s allowance."
          : null}
      </p>

      {!usageRes.ok ? (
        <p className="mt-4 text-sm text-fail" role="alert">
          {usageRes.error || "Couldn’t load plan usage."}
        </p>
      ) : null}

      <div
        className={`mt-8 grid gap-10 lg:items-start ${
          hasPlatformKeys
            ? "lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)]"
            : "lg:grid-cols-1 lg:max-w-2xl"
        }`}
      >
        {hasPlatformKeys && usageRes.ok ? (
          <div>
            <PlanUsagePanel usage={usageRes.data} />
          </div>
        ) : null}

        <div id="provider-keys">
          <h2 className="text-[15px] font-medium text-ink">Provider keys</h2>
          <p className="mt-1 text-sm text-ink-2">
            {hasPlatformKeys
              ? "Workspace keys always win over the platform’s."
              : "Add the keys Humbug should use for analysis, personas and scoring."}
          </p>
          {keysRes.ok ? (
            <ProviderKeysPanel initial={keysRes.data.keys} canManage={canManage} />
          ) : (
            <p className="mt-6 text-sm text-fail" role="alert">
              {keysRes.error || "Couldn’t load provider keys."}
            </p>
          )}

          <p className="mt-4 max-w-xl text-sm text-ink-2">
            An OpenAI or Anthropic key gives the best results for analysis, personas and
            scoring. A free Groq key from{" "}
            <a
              href="https://console.groq.com"
              target="_blank"
              rel="noreferrer"
              className="underline-offset-2 hover:underline"
            >
              console.groq.com
            </a>{" "}
            is enough to try Humbug out.
          </p>

          {!canManage ? (
            <p className="mt-4 max-w-xl text-sm text-ink-3">
              You can see which providers are set. Ask an owner or admin to add or change
              keys.
            </p>
          ) : null}
        </div>
      </div>
    </>
  );
}

function ProjectsBack() {
  return <BackLink href="/dashboard" label="Projects" />;
}

function SettingsSkeleton() {
  return (
    <>
      <ProjectsBack />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Settings</h1>
      <p className="mt-2 text-ink-2">Loading…</p>
    </>
  );
}

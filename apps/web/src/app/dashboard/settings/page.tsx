import { Suspense } from "react";
import { BackLink } from "@/components/back-link";
import { apiGet, type Me, type ProviderKeyList } from "@/lib/api";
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
  const keysRes = await apiGet<ProviderKeyList>("/v1/provider-keys");

  return (
    <>
      <ProjectsBack />
      <h1 className="mt-6 font-display text-3xl font-semibold tracking-tight">Settings</h1>
      <p className="mt-2 max-w-2xl text-sm text-ink-2">
        Keys are encrypted and only used to run your rounds. The caller and the validator
        must use different providers — add at least two.
      </p>

      {keysRes.ok ? (
        <ProviderKeysPanel initial={keysRes.data.keys} canManage={canManage} />
      ) : (
        <p className="mt-6 text-sm text-fail" role="alert">
          {keysRes.error || "Couldn’t load provider keys."}
        </p>
      )}

      {!canManage ? (
        <p className="mt-4 max-w-xl text-sm text-ink-3">
          You can see which providers are set. Ask an owner or admin to add or change keys.
        </p>
      ) : null}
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

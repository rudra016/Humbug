"use client";

import { CreateOrganization, OrganizationList } from "@clerk/nextjs";
import { paperAppearance } from "@/lib/clerk-appearance";

/**
 * Shown when the signed-in user has no active Clerk organization.
 * Workspaces are orgs; pick an existing one or create a new one.
 */
export function WorkspaceSetup() {
  return (
    <section className="mt-10 max-w-xl">
      <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
        <p className="font-mono text-xs uppercase tracking-[0.14em] text-ink-3">
          Workspace
        </p>
        <h2 className="mt-2 font-display text-xl font-semibold tracking-tight">
          Create or choose a workspace
        </h2>
        <p className="mt-2 text-sm text-ink-2">
          Projects live inside a workspace. Create one, or pick an existing
          organization to continue.
        </p>

        <div className="mt-6 space-y-6">
          <div>
            <p className="mb-2 text-sm font-medium text-ink">Your workspaces</p>
            <OrganizationList
              hidePersonal
              afterSelectOrganizationUrl="/dashboard"
              afterCreateOrganizationUrl="/dashboard"
              skipInvitationScreen
              appearance={paperAppearance}
            />
          </div>

          <div className="border-t border-line pt-6">
            <p className="mb-2 text-sm font-medium text-ink">Create a workspace</p>
            <CreateOrganization
              afterCreateOrganizationUrl="/dashboard"
              skipInvitationScreen
              appearance={paperAppearance}
            />
          </div>
        </div>
      </div>
    </section>
  );
}

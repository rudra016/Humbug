"use client";

import { CreateOrganization, OrganizationList } from "@clerk/nextjs";

/**
 * Shown when the signed-in user has no active Clerk organization.
 * Workspaces are orgs; pick an existing one or create a new one.
 */
export function WorkspaceSetup() {
  return (
    <section className="mt-10 max-w-xl">
      <div className="rounded-card border border-line bg-card p-5 shadow-hairline">
        <h2 className="font-display text-xl font-semibold tracking-tight">
          Create or choose a workspace
        </h2>
        <p className="mt-2 text-sm text-ink-2">
          Projects live inside a workspace. Create one, or pick an existing
          organization to continue.
        </p>

        <div className="mt-6 space-y-8">
          <div>
            <p className="mb-2 text-[15px] font-medium text-ink">Your workspaces</p>
            <OrganizationList
              hidePersonal
              afterSelectOrganizationUrl="/dashboard"
              afterCreateOrganizationUrl="/dashboard"
              skipInvitationScreen
            />
          </div>

          <div>
            <p className="mb-2 text-[15px] font-medium text-ink">Create a workspace</p>
            <CreateOrganization
              afterCreateOrganizationUrl="/dashboard"
              skipInvitationScreen
            />
          </div>
        </div>
      </div>
    </section>
  );
}

import Link from "next/link";
import { adapterLabel, type Project } from "@/lib/api-types";
import { ProjectRowActions } from "./project-actions";

export function ProjectsTable({
  projects,
  canWrite,
  canDelete,
}: {
  projects: Project[];
  canWrite: boolean;
  canDelete: boolean;
}) {
  if (projects.length === 0) {
    return (
      <div className="mt-8 rounded-card border border-dashed border-line px-6 py-10 text-center">
        <p className="text-sm text-ink-3">
          No projects yet. Use New project to point Humbug at a bot endpoint.
        </p>
      </div>
    );
  }

  const showActions = canWrite || canDelete;

  return (
    <div className="mt-8 overflow-x-auto rounded-card border border-line bg-card shadow-hairline">
      <table className="w-full min-w-[520px] text-left text-sm">
        <thead className="bg-paper-sunk text-ink-3">
          <tr>
            <th className="px-4 py-2.5 font-medium">Name</th>
            <th className="px-4 py-2.5 font-medium">Adapter</th>
            <th className="px-4 py-2.5 font-medium">Created</th>
            {showActions ? (
              <th className="px-4 py-2.5 text-right font-medium">
                <span className="sr-only">Actions</span>
              </th>
            ) : null}
          </tr>
        </thead>
        <tbody>
          {projects.map((p) => (
            // The name link stretches over the whole row, so a click anywhere opens
            // the project; the actions cell sits above that layer.
            <tr
              key={p.id}
              className="relative border-t border-line/70 hover:bg-paper-sunk/60"
            >
              <td className="px-4 py-2.5">
                <Link
                  href={`/dashboard/projects/${p.slug}`}
                  className="font-medium text-ink underline-offset-2 after:absolute after:inset-0 hover:underline focus-visible:outline-none focus-visible:after:rounded-control focus-visible:after:ring-2 focus-visible:after:ring-accent/40"
                >
                  {p.name}
                </Link>
              </td>
              <td className="px-4 py-2.5 text-ink-2">{adapterLabel(p.bot_config)}</td>
              <td className="px-4 py-2.5 tabular-nums text-ink-2">{formatDate(p.created_at)}</td>
              {showActions ? (
                <td className="relative z-10 px-4 py-2.5">
                  <ProjectRowActions
                    project={p}
                    canWrite={canWrite}
                    canDelete={canDelete}
                  />
                </td>
              ) : null}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function formatDate(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleDateString(undefined, {
    year: "numeric",
    month: "short",
    day: "numeric",
  });
}

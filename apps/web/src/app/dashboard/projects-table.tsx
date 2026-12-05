import Link from "next/link";
import { adapterLabel, type Project } from "@/lib/api";

export function ProjectsTable({ projects }: { projects: Project[] }) {
  if (projects.length === 0) {
    return (
      <p className="mt-6 max-w-xl text-ink-2">
        No projects yet. Create one below and point it at a bot endpoint.
      </p>
    );
  }

  return (
    <div className="mt-8 overflow-x-auto rounded-card border border-line bg-card shadow-hairline">
      <table className="w-full min-w-[520px] text-left text-sm">
        <thead className="border-b border-line bg-paper-sunk text-ink-3">
          <tr>
            <th className="px-4 py-2.5 font-medium">Name</th>
            <th className="px-4 py-2.5 font-medium">Adapter</th>
            <th className="px-4 py-2.5 font-medium">Created</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-line">
          {projects.map((p) => (
            <tr key={p.id} className="hover:bg-paper-sunk/60">
              <td className="px-4 py-2.5">
                <Link
                  href={`/dashboard/projects/${p.slug}`}
                  className="font-medium text-ink underline-offset-2 hover:underline"
                >
                  {p.name}
                </Link>
              </td>
              <td className="px-4 py-2.5 font-mono text-[13px] text-ink-2">
                {adapterLabel(p.bot_config)}
              </td>
              <td className="px-4 py-2.5 font-mono text-[13px] text-ink-2">
                {formatDate(p.created_at)}
              </td>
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

import { Suspense } from "react";
import { notFound } from "next/navigation";
import { BackLink } from "@/components/back-link";
import { apiGet, type Me } from "@/lib/api";
import type { IssueList } from "@/lib/issue-types";
import type { RoundDetail, RoundReport } from "@/lib/round-types";
import { LiveRound } from "./live-round";
import { PageLoader } from "@/components/page-loader";

type PageProps = { params: Promise<{ slug: string; id: string }> };

export default function RoundPage({ params }: PageProps) {
  return (
    <Suspense fallback={<PageLoader label="Loading round…" />}>
      <RoundBody params={params} />
    </Suspense>
  );
}

async function RoundBody({ params }: PageProps) {
  const { slug, id } = await params;
  const [roundRes, meRes, reportRes, issuesRes] = await Promise.all([
    apiGet<RoundDetail>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}`,
    ),
    apiGet<Me>("/v1/me"),
    apiGet<RoundReport>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}/report`,
    ),
    apiGet<IssueList>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}/issues`,
    ),
  ]);

  if (!roundRes.ok) {
    if (roundRes.status === 404) notFound();
    return (
      <>
        <ProjectBack slug={slug} />
        <p className="mt-6 text-sm text-fail" role="alert">
          {roundRes.error || "Couldn’t load this round."}
        </p>
      </>
    );
  }

  const round = roundRes.data;
  const role = meRes.ok ? meRes.data.workspace?.role : undefined;
  const canWrite = role === "owner" || role === "admin" || role === "member";
  const canRescore = role === "owner" || role === "admin";
  const report = reportRes.ok
    ? reportRes.data
    : {
        round,
        personas: [],
        errors: [],
      };
  const issues = issuesRes.ok ? (issuesRes.data.issues ?? []) : [];
  const issuesError = issuesRes.ok
    ? undefined
    : issuesRes.error || "Couldn’t load issues for this round.";

  return (
    <>
      <ProjectBack slug={slug} />
      <LiveRound
        slug={slug}
        initial={round}
        initialReport={report}
        initialIssues={issues}
        issuesError={issuesError}
        canWrite={canWrite}
        canRescore={canRescore}
        initialShare={round.share ?? null}
      />
    </>
  );
}

function ProjectBack({ slug }: { slug: string }) {
  return (
    <BackLink
      href={`/dashboard/projects/${encodeURIComponent(slug)}`}
      label="Project"
    />
  );
}

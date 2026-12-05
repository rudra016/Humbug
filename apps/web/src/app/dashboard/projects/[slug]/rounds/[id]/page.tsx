import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { apiGet, type Me } from "@/lib/api";
import type { RoundDetail, RoundReport } from "@/lib/round-types";
import { LiveRound } from "./live-round";

type PageProps = { params: Promise<{ slug: string; id: string }> };

export default function RoundPage({ params }: PageProps) {
  return (
    <Suspense fallback={<p className="text-ink-2">Loading round…</p>}>
      <RoundBody params={params} />
    </Suspense>
  );
}

async function RoundBody({ params }: PageProps) {
  const { slug, id } = await params;
  const [roundRes, meRes, reportRes] = await Promise.all([
    apiGet<RoundDetail>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}`,
    ),
    apiGet<Me>("/v1/me"),
    apiGet<RoundReport>(
      `/v1/projects/${encodeURIComponent(slug)}/rounds/${encodeURIComponent(id)}/report`,
    ),
  ]);

  if (!roundRes.ok) {
    if (roundRes.status === 404) notFound();
    return (
      <>
        <BackLink slug={slug} />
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

  return (
    <>
      <BackLink slug={slug} />
      <LiveRound
        slug={slug}
        initial={round}
        initialReport={report}
        canWrite={canWrite}
        canRescore={canRescore}
      />
    </>
  );
}

function BackLink({ slug }: { slug: string }) {
  return (
    <Link
      href={`/dashboard/projects/${encodeURIComponent(slug)}`}
      className="text-sm text-ink-2 underline-offset-2 hover:underline"
    >
      ← Project
    </Link>
  );
}

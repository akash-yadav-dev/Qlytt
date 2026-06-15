"use client";

import messages from "@/messages/en.json";
import { getSummary, listJobs } from "@/lib/api";
import { formatNumber, formatPercent } from "@/lib/format";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { ErrorState, LoadingState } from "@/components/ui/data-state";
import { StatCard } from "@/components/ui/stat-card";
import { JobTable } from "@/components/jobs/job-table";

export default function OverviewPage() {
  const summary = useResource(getSummary, 10_000);
  const recent = useResource(() => listJobs({ limit: 8 }), 10_000);
  const refresh = () => { void summary.refresh(); void recent.refresh(); };
  return (
    <>
      <PageHeader eyebrow="Installation" title={messages.overview.title} description={messages.overview.description} refreshing={summary.refreshing || recent.refreshing} onRefresh={refresh} />
      {summary.loading ? <LoadingState /> : summary.error || !summary.data ? <ErrorState error={summary.error ?? new Error("Summary was not returned")} onRetry={summary.refresh} /> : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <StatCard label="Visible jobs" value={formatNumber(summary.data.total)} detail={summary.data.source === "visible-jobs" ? "Derived from the latest API window" : "All retained jobs"} icon="briefcase" />
          <StatCard label="Queued" value={formatNumber(summary.data.queued + summary.data.scheduled)} detail={`${formatNumber(summary.data.scheduled)} scheduled`} icon="queue" />
          <StatCard label="Running" value={formatNumber(summary.data.running)} detail="Current execution attempts" icon="activity" />
          <StatCard label="Success rate" value={formatPercent(summary.data.successRate)} detail={`${formatNumber(summary.data.dead + summary.data.failed)} failed or dead`} icon="clock" />
        </div>
      )}
      <section className="mt-8"><div className="mb-4 flex items-end justify-between"><div><p className="eyebrow">Activity</p><h2 className="mt-2 font-display text-xl font-semibold">Recent jobs</h2></div></div>{recent.loading ? <LoadingState /> : recent.error || !recent.data ? <ErrorState error={recent.error ?? new Error("Jobs were not returned")} onRetry={recent.refresh} /> : <JobTable jobs={recent.data} />}</section>
    </>
  );
}

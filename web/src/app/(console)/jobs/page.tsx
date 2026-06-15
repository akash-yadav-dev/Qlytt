"use client";

import { Suspense, useState } from "react";
import { useSearchParams } from "next/navigation";
import messages from "@/messages/en.json";
import { listJobs } from "@/lib/api";
import type { JobState } from "@/lib/types";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { JobDetail } from "@/components/jobs/job-detail";
import { JobTable } from "@/components/jobs/job-table";
import { ErrorState, LoadingState } from "@/components/ui/data-state";
import { Icon } from "@/components/ui/icon";

const states: Array<JobState | ""> = ["", "queued", "scheduled", "running", "succeeded", "failed", "dead", "cancelled"];

export default function JobsPage() {
  return <Suspense fallback={<LoadingState label="Loading job filters" />}><JobsPageContent /></Suspense>;
}

function JobsPageContent() {
  const [query, setQuery] = useState("");
  const [state, setState] = useState<JobState | "">("");
  const selectedID = useSearchParams().get("id") ?? "";
  const jobs = useResource(() => listJobs({ state: state || undefined, limit: 100 }), 8_000);
  const filtered = (jobs.data ?? []).filter((job) => [job.name, job.id, job.queue].some((value) => value.toLowerCase().includes(query.toLowerCase())));
  return (
    <>
      <PageHeader eyebrow="Operations" title={messages.jobs.title} description={messages.jobs.description} refreshing={jobs.refreshing} onRefresh={jobs.refresh} />
      {selectedID ? <JobDetail id={selectedID} /> : null}
      <div className="mb-5 flex flex-col gap-3 sm:flex-row">
        <label className="relative flex-1"><span className="sr-only">Search jobs</span><Icon name="search" className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-subtle" /><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search by name, queue, or job ID" className="h-11 w-full rounded-md border border-outline bg-surface-low pl-10 pr-4 text-sm text-foreground placeholder:text-subtle focus:border-primary" /></label>
        <select value={state} onChange={(event) => setState(event.target.value as JobState | "")} className="h-11 min-w-44 rounded-md border border-outline bg-surface-low px-3 text-sm text-muted focus:border-primary">{states.map((value) => <option key={value || "all"} value={value}>{value ? value[0].toUpperCase() + value.slice(1) : "All states"}</option>)}</select>
      </div>
      {jobs.loading ? <LoadingState /> : jobs.error ? <ErrorState error={jobs.error} onRetry={jobs.refresh} /> : <JobTable jobs={filtered} />}
    </>
  );
}

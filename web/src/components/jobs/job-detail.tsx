"use client";

import { useState } from "react";
import Link from "next/link";
import { cancelJob, getJob, retryJob } from "@/lib/api";
import { formatDate, formatDuration, shortID } from "@/lib/format";
import { useResource } from "@/lib/use-resource";
import { Button } from "@/components/ui/button";
import { ErrorState, LoadingState } from "@/components/ui/data-state";
import { Icon } from "@/components/ui/icon";
import { JSONView } from "@/components/ui/json-view";
import { StatusBadge } from "@/components/ui/status-badge";

export function JobDetail({ id }: { id: string }) {
  const resource = useResource(() => getJob(id), 5_000);
  const [actionError, setActionError] = useState<string>();
  const [acting, setActing] = useState(false);
  if (resource.loading) return <LoadingState label="Loading job" />;
  if (resource.error || !resource.data) return <ErrorState error={resource.error ?? new Error("Job was not returned")} onRetry={resource.refresh} />;
  const job = resource.data;
  const runAction = async (action: "cancel" | "retry") => {
    setActing(true); setActionError(undefined);
    try {
      if (action === "cancel") await cancelJob(job.id); else await retryJob(job.id);
      await resource.refresh();
    } catch (error) {
      setActionError(error instanceof Error ? error.message : String(error));
    } finally { setActing(false); }
  };
  return (
    <section className="panel mb-6 overflow-hidden border-primary/20">
      <div className="flex flex-col gap-4 border-b border-outline bg-primary/[0.035] p-5 sm:flex-row sm:items-start sm:justify-between sm:p-6">
        <div><div className="flex flex-wrap items-center gap-3"><h2 className="font-display text-xl font-semibold">{job.name}</h2><StatusBadge state={job.displayState || job.state} /></div><p className="mono mt-2 text-xs text-subtle" title={job.id}>{shortID(job.id)} · {job.queue}</p></div>
        <div className="flex items-center gap-2"><Button variant="danger" disabled={acting || ["succeeded", "cancelled"].includes(job.state)} onClick={() => void runAction("cancel")}>Cancel</Button><Button disabled={acting || !["failed", "dead", "cancelled"].includes(job.state)} onClick={() => void runAction("retry")}>Retry</Button><Link href="/jobs/" className="rounded-md p-2 text-muted hover:bg-white/5 hover:text-foreground" aria-label="Close job details"><Icon name="x" className="size-5" /></Link></div>
      </div>
      {actionError ? <p className="border-b border-danger/20 bg-danger/10 px-6 py-3 text-sm text-danger">{actionError}</p> : null}
      <div className="grid gap-6 p-5 sm:p-6 lg:grid-cols-[minmax(0,1fr)_minmax(18rem,0.55fr)]">
        <div className="space-y-3"><JSONView label="Payload" value={job.payload} />{job.result !== undefined ? <JSONView label="Result" value={job.result} /> : null}{job.lastError ? <div className="rounded-lg border border-danger/20 bg-danger/[0.06] p-4"><p className="text-xs font-semibold uppercase tracking-wider text-danger">Last error</p><p className="mt-2 whitespace-pre-wrap text-sm leading-6 text-muted">{job.lastError}</p></div> : null}</div>
        <dl className="grid content-start gap-4 rounded-lg border border-outline bg-background/50 p-4 text-sm">
          <Detail label="Attempt" value={`${job.attempt} of ${job.maxRetries + 1}`} /><Detail label="Priority" value={String(job.priority)} /><Detail label="Timeout" value={formatDuration(job.timeoutMs)} /><Detail label="Run at" value={formatDate(job.runAt)} /><Detail label="Started" value={formatDate(job.startedAt)} /><Detail label="Completed" value={formatDate(job.completedAt)} /><Detail label="Worker" value={job.workerId ? shortID(job.workerId) : "—"} mono />
        </dl>
      </div>
    </section>
  );
}

function Detail({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
  return <div className="flex items-start justify-between gap-4 border-b border-outline pb-3 last:border-0 last:pb-0"><dt className="text-muted">{label}</dt><dd className={mono ? "mono text-right text-xs text-foreground" : "text-right text-foreground"}>{value}</dd></div>;
}

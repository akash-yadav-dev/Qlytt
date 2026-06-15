"use client";

import messages from "@/messages/en.json";
import { getQueues } from "@/lib/api";
import { formatNumber } from "@/lib/format";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/data-state";
import { StatusBadge } from "@/components/ui/status-badge";

export default function QueuesPage() {
  const queues = useResource(getQueues, 10_000);
  return <><PageHeader eyebrow="Routing" title={messages.queues.title} description={messages.queues.description} refreshing={queues.refreshing} onRefresh={queues.refresh} />{queues.loading ? <LoadingState /> : queues.error ? <ErrorState error={queues.error} onRetry={queues.refresh} /> : !queues.data?.length ? <EmptyState title="No queues yet" description="A queue appears after its first job is submitted." /> : <div className="grid gap-4 lg:grid-cols-2">{queues.data.map((queue) => <article key={queue.name} className="panel p-6"><div className="flex items-start justify-between"><div><p className="eyebrow">Queue</p><h2 className="mt-2 font-display text-xl font-semibold">{queue.name}</h2></div><span className="mono text-sm text-muted">{formatNumber(queue.total)} jobs</span></div><div className="mt-7 grid grid-cols-2 gap-3 sm:grid-cols-4"><QueueMetric label="Queued" value={queue.queued} state="queued" /><QueueMetric label="Running" value={queue.running} state="running" /><QueueMetric label="Succeeded" value={queue.succeeded} state="succeeded" /><QueueMetric label="Failed" value={queue.failed + queue.dead} state="failed" /></div></article>)}</div>}</>;
}

function QueueMetric({ label, value, state }: { label: string; value: number; state: string }) {
  return <div className="rounded-lg border border-outline bg-background/45 p-3"><StatusBadge state={state} /><p className="mono mt-3 text-xl font-semibold">{formatNumber(value)}</p><p className="mt-1 text-[11px] text-subtle">{label}</p></div>;
}

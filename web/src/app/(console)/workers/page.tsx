"use client";

import messages from "@/messages/en.json";
import { getWorkers } from "@/lib/api";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/data-state";
import { Icon } from "@/components/ui/icon";

export default function WorkersPage() {
  const workers = useResource(getWorkers, 5_000);
  return <><PageHeader eyebrow="Execution" title={messages.workers.title} description={messages.workers.description} refreshing={workers.refreshing} onRefresh={workers.refresh} />{workers.loading ? <LoadingState /> : workers.error ? <ErrorState error={workers.error} onRetry={workers.refresh} /> : !workers.data?.length ? <EmptyState title="No workers connected" description="Start a Qlytt SDK worker and its capacity will appear here." /> : <div className="grid gap-4 lg:grid-cols-2">{workers.data.map((worker) => { const utilization = worker.concurrency === 0 ? 0 : worker.active / worker.concurrency; return <article key={worker.id} className="panel p-6"><div className="flex items-start justify-between gap-4"><div className="flex items-center gap-3"><div className="rounded-lg border border-primary/15 bg-primary/10 p-2.5 text-primary"><Icon name="server" className="size-5" /></div><div><h2 className="font-display font-semibold">{worker.id}</h2><p className="mt-1 text-xs text-muted">Queue: {worker.queue}</p></div></div><span className="flex items-center gap-2 text-xs text-success"><span className="size-2 rounded-full bg-success" />Connected</span></div><div className="mt-7"><div className="mb-2 flex justify-between text-xs text-muted"><span>Capacity</span><span className="mono">{worker.active} active / {worker.concurrency}</span></div><div className="h-2 overflow-hidden rounded-full bg-surface-highest"><div className="h-full rounded-full bg-primary transition-[width]" style={{ width: `${Math.min(100, utilization * 100)}%` }} /></div></div></article>; })}</div>}</>;
}

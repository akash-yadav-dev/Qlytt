"use client";

import messages from "@/messages/en.json";
import { getEvents } from "@/lib/api";
import { formatDate, shortID } from "@/lib/format";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { EmptyState, ErrorState, LoadingState } from "@/components/ui/data-state";

export default function EventsPage() {
  const events = useResource(getEvents, 5_000);
  return <><PageHeader eyebrow="Audit" title={messages.events.title} description={messages.events.description} refreshing={events.refreshing} onRefresh={events.refresh} />{events.loading ? <LoadingState /> : events.error ? <ErrorState error={events.error} onRetry={events.refresh} /> : !events.data?.length ? <EmptyState title="No operational events" description="Qlytt events will appear after the server event API is enabled." /> : <div className="panel divide-y divide-outline overflow-hidden">{events.data.map((event) => <article key={event.id} className="grid gap-2 p-5 sm:grid-cols-[10rem_minmax(0,1fr)_auto] sm:items-center"><span className="mono text-xs text-primary">{event.type}</span><div><p className="text-sm text-foreground">{event.message}</p>{event.jobId ? <p className="mono mt-1 text-[11px] text-subtle">Job {shortID(event.jobId)}</p> : null}</div><time className="text-xs text-muted">{formatDate(event.createdAt)}</time></article>)}</div>}</>;
}

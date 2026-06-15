"use client";

import messages from "@/messages/en.json";
import { getSystemInfo } from "@/lib/api";
import { useResource } from "@/lib/use-resource";
import { PageHeader } from "@/components/layout/page-header";
import { ErrorState, LoadingState } from "@/components/ui/data-state";

export default function SettingsPage() {
  const info = useResource(getSystemInfo, 30_000);
  return <><PageHeader eyebrow="Configuration" title={messages.settings.title} description={messages.settings.description} refreshing={info.refreshing} onRefresh={info.refresh} />{info.loading ? <LoadingState /> : info.error || !info.data ? <ErrorState error={info.error ?? new Error("System information was not returned")} onRetry={info.refresh} /> : <div className="grid gap-6 lg:grid-cols-2"><section className="panel p-6"><p className="eyebrow">Runtime</p><h2 className="mt-2 font-display text-xl font-semibold">Server information</h2><dl className="mt-6 space-y-4"><Setting label="Version" value={info.data.version ?? "Unknown"} /><Setting label="Database" value={info.data.database ?? "SQLite"} /><Setting label="Lease duration" value={info.data.leaseDuration ?? "Server default"} /><Setting label="Web console" value={info.data.uiEnabled ? "Enabled" : "Disabled"} /></dl></section><section className="panel p-6"><p className="eyebrow">Privacy</p><h2 className="mt-2 font-display text-xl font-semibold">Installation ownership</h2><p className="mt-4 text-sm leading-7 text-muted">This console operates only against the connected Qlytt installation. Account, session, job, and settings data are not sent to a Qlytt-managed service.</p><p className="mt-4 rounded-lg border border-outline bg-background/50 p-4 text-xs leading-6 text-subtle">Environment variables remain the authoritative source for security-sensitive deployment settings.</p></section></div>}</>;
}

function Setting({ label, value }: { label: string; value: string }) { return <div className="flex items-start justify-between gap-6 border-b border-outline pb-4 last:border-0"><dt className="text-sm text-muted">{label}</dt><dd className="mono max-w-[60%] break-all text-right text-xs text-foreground">{value}</dd></div>; }

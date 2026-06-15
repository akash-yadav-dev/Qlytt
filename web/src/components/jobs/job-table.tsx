"use client";

import Link from "next/link";
import type { Job } from "@/lib/types";
import { formatDate, shortID } from "@/lib/format";
import { StatusBadge } from "@/components/ui/status-badge";
import { EmptyState } from "@/components/ui/data-state";

export function JobTable({ jobs }: { jobs: Job[] }) {
  if (jobs.length === 0) return <EmptyState title="No jobs found" description="Jobs matching the current filters will appear here." />;
  return (
    <div className="panel overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full min-w-[780px] border-collapse text-left text-sm">
          <thead className="border-b border-outline bg-surface/70 text-[11px] uppercase tracking-[0.1em] text-subtle">
            <tr><th className="px-5 py-4 font-medium">Job</th><th className="px-5 py-4 font-medium">Queue</th><th className="px-5 py-4 font-medium">State</th><th className="px-5 py-4 font-medium">Attempt</th><th className="px-5 py-4 font-medium">Created</th><th className="px-5 py-4 font-medium" /></tr>
          </thead>
          <tbody className="divide-y divide-outline">
            {jobs.map((job) => (
              <tr key={job.id} className="transition-colors hover:bg-white/[0.025]">
                <td className="px-5 py-4"><p className="font-medium text-foreground">{job.name}</p><p className="mono mt-1 text-[11px] text-subtle" title={job.id}>{shortID(job.id)}</p></td>
                <td className="px-5 py-4 text-muted">{job.queue}</td>
                <td className="px-5 py-4"><StatusBadge state={job.displayState || job.state} /></td>
                <td className="mono px-5 py-4 text-muted">{job.attempt}/{job.maxRetries + 1}</td>
                <td className="px-5 py-4 text-xs text-muted">{formatDate(job.createdAt)}</td>
                <td className="px-5 py-4 text-right"><Link href={`/jobs/?id=${encodeURIComponent(job.id)}`} className="text-xs font-medium text-primary hover:text-primary-strong">Inspect</Link></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

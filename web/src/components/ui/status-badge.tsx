import { cn } from "@/lib/classnames";

const styles: Record<string, string> = {
  succeeded: "border-success/20 bg-success/10 text-success",
  running: "border-info/20 bg-info/10 text-info",
  queued: "border-primary/20 bg-primary/10 text-primary-strong",
  scheduled: "border-warning/20 bg-warning/10 text-warning",
  delayed: "border-warning/20 bg-warning/10 text-warning",
  retrying: "border-warning/20 bg-warning/10 text-warning",
  failed: "border-danger/20 bg-danger/10 text-danger",
  dead: "border-danger/30 bg-danger/10 text-danger",
  cancelled: "border-outline bg-surface-highest text-muted"
};

export function StatusBadge({ state }: { state: string }) {
  return (
    <span className={cn("inline-flex items-center rounded-full border px-2.5 py-1 text-[11px] font-semibold capitalize tracking-wide", styles[state] ?? styles.cancelled)}>
      {state}
    </span>
  );
}

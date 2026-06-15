import type { IconName } from "./icon";
import { Icon } from "./icon";

export function StatCard({ label, value, detail, icon }: { label: string; value: string; detail?: string; icon: IconName }) {
  return (
    <article className="panel relative overflow-hidden p-5 sm:p-6">
      <div className="absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-primary/40 to-transparent" />
      <div className="flex items-start justify-between gap-4">
        <div>
          <p className="text-xs font-medium uppercase tracking-[0.12em] text-subtle">{label}</p>
          <p className="mono mt-4 text-3xl font-semibold tracking-tight text-foreground">{value}</p>
          {detail ? <p className="mt-2 text-xs text-muted">{detail}</p> : null}
        </div>
        <div className="rounded-lg border border-primary/15 bg-primary/[0.08] p-2.5 text-primary"><Icon name={icon} className="size-4" /></div>
      </div>
    </article>
  );
}

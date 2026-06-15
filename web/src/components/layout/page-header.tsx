import { Button } from "@/components/ui/button";
import { Icon } from "@/components/ui/icon";

export function PageHeader({ eyebrow, title, description, refreshing, onRefresh }: { eyebrow: string; title: string; description: string; refreshing?: boolean; onRefresh?: () => void }) {
  return (
    <header className="mb-8 flex flex-col gap-5 border-b border-outline pb-7 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <p className="eyebrow">{eyebrow}</p>
        <h1 className="mt-3 font-display text-3xl font-semibold tracking-[-0.035em] sm:text-4xl">{title}</h1>
        <p className="mt-3 max-w-2xl text-sm leading-6 text-muted">{description}</p>
      </div>
      {onRefresh ? <Button onClick={onRefresh} disabled={refreshing}><Icon name="refresh" className={refreshing ? "size-4 animate-spin" : "size-4"} />Refresh</Button> : null}
    </header>
  );
}

import { Button } from "./button";
import { Icon } from "./icon";

export function LoadingState({ label = "Loading data" }: { label?: string }) {
  return (
    <div className="panel flex min-h-56 items-center justify-center p-8 text-muted">
      <div className="flex items-center gap-3 text-sm"><Icon name="refresh" className="size-4 animate-spin text-primary" />{label}</div>
    </div>
  );
}

export function EmptyState({ title, description }: { title: string; description: string }) {
  return (
    <div className="panel flex min-h-56 flex-col items-center justify-center px-8 py-12 text-center">
      <div className="mb-4 rounded-xl border border-primary/20 bg-primary/10 p-3 text-primary"><Icon name="queue" className="size-5" /></div>
      <h3 className="font-display text-base font-semibold">{title}</h3>
      <p className="mt-2 max-w-md text-sm leading-6 text-muted">{description}</p>
    </div>
  );
}

export function ErrorState({ error, onRetry }: { error: Error; onRetry?: () => void }) {
  return (
    <div className="panel border-danger/20 bg-danger/[0.04] p-6">
      <p className="text-sm font-semibold text-danger">Unable to load this data</p>
      <p className="mt-2 max-w-2xl text-sm leading-6 text-muted">{error.message}</p>
      {onRetry ? <Button className="mt-5" onClick={onRetry}><Icon name="refresh" className="size-4" />Try again</Button> : null}
    </div>
  );
}

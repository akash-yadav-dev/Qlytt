import { safeJSON } from "@/lib/format";

export function JSONView({ label, value }: { label: string; value: unknown }) {
  return (
    <details className="group rounded-lg border border-outline bg-background/60">
      <summary className="flex min-h-11 list-none items-center justify-between px-4 text-sm font-medium text-muted hover:text-foreground">
        {label}<span className="text-primary transition-transform group-open:rotate-90">›</span>
      </summary>
      <pre className="max-h-80 overflow-auto border-t border-outline p-4 font-mono text-xs leading-6 text-muted">{safeJSON(value)}</pre>
    </details>
  );
}

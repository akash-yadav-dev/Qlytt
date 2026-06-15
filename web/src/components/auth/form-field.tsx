import type { InputHTMLAttributes } from "react";

export function FormField({ label, hint, ...props }: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string }) {
  return <label className="block"><span className="mb-2 block text-xs font-medium text-muted">{label}</span><input className="h-11 w-full rounded-md border border-outline bg-background/70 px-3 text-sm text-foreground placeholder:text-subtle focus:border-primary" {...props} />{hint ? <span className="mt-2 block text-[11px] leading-5 text-subtle">{hint}</span> : null}</label>;
}

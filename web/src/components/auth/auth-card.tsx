import type { ReactNode } from "react";
import Link from "next/link";

export function AuthCard({ eyebrow, title, description, children, footer }: { eyebrow: string; title: string; description: string; children: ReactNode; footer?: ReactNode }) {
  return <main className="relative flex min-h-screen items-center justify-center overflow-hidden px-4 py-12"><div className="pointer-events-none absolute inset-0 grid-fade" /><section className="panel relative w-full max-w-md p-7 sm:p-9"><Link href="/" className="mb-9 flex items-center gap-3"><span className="flex size-11 items-center justify-center rounded-xl border border-primary/25 bg-primary/10 font-display text-xl font-bold text-primary shadow-glow">Q</span><span className="font-display text-lg font-semibold">Qlytt</span></Link><p className="eyebrow">{eyebrow}</p><h1 className="mt-3 font-display text-3xl font-semibold tracking-[-0.035em]">{title}</h1><p className="mt-3 text-sm leading-6 text-muted">{description}</p><div className="mt-8">{children}</div>{footer ? <div className="mt-7 border-t border-outline pt-5 text-xs leading-5 text-subtle">{footer}</div> : null}</section></main>;
}

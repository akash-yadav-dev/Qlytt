"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useState, type ReactNode } from "react";
import messages from "@/messages/en.json";
import { cn } from "@/lib/classnames";
import { Icon, type IconName } from "@/components/ui/icon";
import { getSession, logout } from "@/lib/api";
import { useResource } from "@/lib/use-resource";

const navigation: Array<{ href: string; label: string; icon: IconName }> = [
  { href: "/", label: messages.nav.overview, icon: "activity" },
  { href: "/jobs/", label: messages.nav.jobs, icon: "briefcase" },
  { href: "/queues/", label: messages.nav.queues, icon: "queue" },
  { href: "/workers/", label: messages.nav.workers, icon: "server" },
  { href: "/events/", label: messages.nav.events, icon: "events" },
  { href: "/settings/", label: messages.nav.settings, icon: "gear" }
];

export function ConsoleShell({ children }: { children: ReactNode }) {
  const pathname = usePathname();
	const router = useRouter();
  const [open, setOpen] = useState(false);
	const session = useResource(getSession);
	const signOut = async () => {
		await logout();
		router.replace("/login/");
	};
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[var(--sidebar-width)_minmax(0,1fr)]">
      <header className="fixed inset-x-0 top-0 z-30 flex h-16 items-center justify-between border-b border-outline bg-background/95 px-4 shadow-[0_8px_32px_rgb(0_0_0_/_0.28)] backdrop-blur-xl lg:hidden">
        <div className="flex items-center gap-3">
          <button
            className={cn("rounded-md border border-outline bg-surface-high p-2 text-muted transition-[opacity,transform] hover:border-outline-strong hover:text-foreground", open && "pointer-events-none -translate-x-2 opacity-0")}
            onClick={() => setOpen(true)}
            aria-label="Open navigation"
            aria-expanded={open}
          >
            <Icon name="menu" className="size-5" />
          </button>
          <Link href="/" className="flex items-center gap-2.5">
            <span className="flex size-8 items-center justify-center rounded-lg border border-primary/25 bg-primary/10 font-display text-sm font-bold text-primary shadow-[0_0_20px_rgb(139_92_246_/_0.18)]">Q</span>
            <span className="font-display text-sm font-semibold tracking-tight">Qlytt Console</span>
          </Link>
        </div>
        <div className="flex items-center gap-2 rounded-full border border-outline bg-surface-low px-3 py-1.5 text-[11px] text-muted">
          <span className="size-1.5 rounded-full bg-success shadow-[0_0_10px_rgb(74_222_128_/_0.55)]" />
          Local
        </div>
      </header>
      {open ? <button className="fixed inset-0 z-30 bg-black/70 lg:hidden" onClick={() => setOpen(false)} aria-label="Close navigation overlay" /> : null}
      <aside className={cn("fixed inset-y-0 left-0 z-40 flex w-[var(--sidebar-width)] -translate-x-full flex-col border-r border-outline bg-background p-4 shadow-[24px_0_64px_rgb(0_0_0_/_0.45)] transition-transform lg:sticky lg:top-0 lg:h-screen lg:translate-x-0 lg:shadow-none", open && "translate-x-0")}>
        <div className="flex items-center justify-between px-2 py-3">
          <Link href="/" className="flex items-center gap-3" onClick={() => setOpen(false)}>
            <span className="flex size-10 items-center justify-center rounded-xl border border-primary/25 bg-primary/10 font-display text-lg font-bold text-primary shadow-glow">Q</span>
            <span><strong className="block font-display text-base">{messages.brand.name}</strong><span className="block text-[11px] text-subtle">Self-hosted console</span></span>
          </Link>
          <button className="p-2 text-muted lg:hidden" onClick={() => setOpen(false)} aria-label="Close navigation"><Icon name="x" className="size-5" /></button>
        </div>
        <nav className="mt-8 space-y-1" aria-label="Console navigation">
          {navigation.map((item) => {
            const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href.replace(/\/$/, ""));
            return (
              <Link key={item.href} href={item.href} onClick={() => setOpen(false)} className={cn("flex min-h-11 items-center gap-3 rounded-lg px-3 text-sm font-medium transition-colors", active ? "border border-primary/15 bg-primary/10 text-primary-strong" : "text-muted hover:bg-white/[0.04] hover:text-foreground")}>
                <Icon name={item.icon} className="size-[18px]" />{item.label}
              </Link>
            );
          })}
        </nav>
		<div className="mt-auto rounded-lg border border-outline bg-surface-low p-4">
		  <div className="flex items-center gap-3"><span className="flex size-8 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary">{session.data?.user?.displayName?.slice(0, 1).toUpperCase() ?? "Q"}</span><div className="min-w-0"><p className="truncate text-xs font-medium text-foreground">{session.data?.user?.displayName ?? "Local owner"}</p><p className="truncate text-[11px] text-subtle">@{session.data?.user?.username ?? "owner"}</p></div></div>
		  <button onClick={() => void signOut()} className="mt-4 w-full rounded-md border border-outline px-3 py-2 text-xs text-muted transition-colors hover:bg-white/5 hover:text-foreground">Sign out</button>
		</div>
      </aside>
      <main className="relative min-w-0 px-[var(--page-gutter)] pb-14 pt-24 lg:pt-8">
        <div className="pointer-events-none absolute inset-x-0 top-0 -z-10 h-96 grid-fade" />
        <div className="mx-auto max-w-[1440px]">
          <div className="mb-7 hidden min-h-10 items-center justify-between border-b border-outline pb-5 lg:flex">
            <div className="flex items-center gap-2 text-xs text-muted">
              <span className="size-2 rounded-full bg-success shadow-[0_0_12px_rgb(74_222_128_/_0.5)]" />
              Connected to local Qlytt
            </div>
            <div className="mono text-[11px] text-subtle">Self-hosted installation</div>
          </div>
          {children}
        </div>
      </main>
    </div>
  );
}

"use client";

import { useEffect, type ReactNode } from "react";
import { usePathname, useRouter } from "next/navigation";
import { getSession } from "@/lib/api";
import { useResource } from "@/lib/use-resource";
import { ErrorState, LoadingState } from "@/components/ui/data-state";

export function AuthGate({ children }: { children: ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const session = useResource(getSession);
  useEffect(() => {
    if (!session.data || session.data.authenticated) return;
    router.replace(session.data.setupRequired ? "/setup/" : `/login/?next=${encodeURIComponent(pathname)}`);
  }, [pathname, router, session.data]);
  if (session.error) {
    return <div className="flex min-h-screen items-center justify-center px-4"><div className="w-full max-w-xl"><ErrorState error={session.error} onRetry={session.refresh} /></div></div>;
  }
  if (session.loading || !session.data?.authenticated) {
    return <div className="flex min-h-screen items-center justify-center px-4"><div className="w-full max-w-md"><LoadingState label="Checking local session" /></div></div>;
  }
  return children;
}

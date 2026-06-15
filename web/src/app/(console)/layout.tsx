import type { ReactNode } from "react";
import { ConsoleShell } from "@/components/layout/console-shell";
import { AuthGate } from "@/components/auth/auth-gate";

export default function ConsoleLayout({ children }: { children: ReactNode }) {
  return <AuthGate><ConsoleShell>{children}</ConsoleShell></AuthGate>;
}

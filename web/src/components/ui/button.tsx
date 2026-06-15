import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/classnames";

export function Button({ className, variant = "secondary", ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "primary" | "secondary" | "danger" | "ghost" }) {
  return (
    <button
      className={cn(
        "inline-flex min-h-10 items-center justify-center gap-2 rounded-md px-4 text-sm font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-40",
        variant === "primary" && "bg-primary text-white shadow-[0_0_24px_rgb(139_92_246_/_0.2)] hover:bg-primary-strong hover:text-background",
        variant === "secondary" && "border border-outline bg-surface-high text-foreground hover:border-outline-strong hover:bg-surface-highest",
        variant === "danger" && "border border-danger/25 bg-danger/10 text-danger hover:bg-danger/20",
        variant === "ghost" && "text-muted hover:bg-white/5 hover:text-foreground",
        className
      )}
      {...props}
    />
  );
}

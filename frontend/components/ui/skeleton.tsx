import { cn } from "@/lib/cn";

// Kerangka saat memuat. Dipakai sebagai pengganti spinner.
export function Skeleton({ className }: { className?: string }) {
  return <div aria-hidden className={cn("animate-pulse rounded-md bg-slate-200", className)} />;
}

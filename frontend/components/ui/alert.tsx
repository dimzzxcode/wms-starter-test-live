import type { ReactNode } from "react";
import { cn } from "@/lib/cn";

type Varian = "info" | "peringatan" | "galat";

const gaya: Record<Varian, string> = {
  info: "border-slate-200 bg-white text-slate-800",
  peringatan: "border-amber-300 bg-amber-50 text-amber-900",
  galat: "border-red-300 bg-red-50 text-red-900",
};

export function Alert({
  varian = "info",
  judul,
  children,
  className,
}: {
  varian?: Varian;
  judul: string;
  children?: ReactNode;
  className?: string;
}) {
  return (
    <div role={varian === "galat" ? "alert" : "status"} className={cn("rounded-md border p-4", gaya[varian], className)}>
      <p className="font-medium">{judul}</p>
      {children ? <div className="mt-1 text-sm">{children}</div> : null}
    </div>
  );
}

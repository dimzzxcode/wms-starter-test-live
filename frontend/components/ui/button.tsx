import type { ButtonHTMLAttributes } from "react";
import { cn } from "@/lib/cn";

type Varian = "utama" | "garis";

const gaya: Record<Varian, string> = {
  utama: "bg-slate-900 text-white hover:bg-slate-700",
  garis: "border border-slate-300 bg-white text-slate-900 hover:bg-slate-100",
};

export function Button({
  varian = "utama",
  className,
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { varian?: Varian }) {
  return (
    <button
      className={cn(
        "inline-flex h-9 items-center justify-center rounded-md px-4 text-sm font-medium transition-colors disabled:pointer-events-none disabled:opacity-50",
        gaya[varian],
        className,
      )}
      {...props}
    />
  );
}

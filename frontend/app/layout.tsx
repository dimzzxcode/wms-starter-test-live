import type { Metadata } from "next";
import type { ReactNode } from "react";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: "WMS Starter",
  description: "Starter live coding WMS",
};

const menu = [
  { href: "/", label: "Beranda" },
  { href: "/produk", label: "Produk" },
  { href: "/pick-list", label: "Pick List" },
  { href: "/pesanan", label: "Pesanan" },
];

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="id">
      <body>
        <header className="border-b border-slate-200 bg-white">
          <nav className="mx-auto flex max-w-5xl items-center gap-6 px-4 py-3">
            <span className="font-semibold">WMS Starter</span>
            {menu.map((m) => (
              <Link key={m.href} href={m.href} className="text-sm text-slate-600 hover:text-slate-900">
                {m.label}
              </Link>
            ))}
          </nav>
        </header>
        <main className="mx-auto max-w-5xl px-4 py-6">{children}</main>
      </body>
    </html>
  );
}

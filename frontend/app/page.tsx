"use client";

import { useEffect, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, apiGet, API_URL } from "@/lib/api";

type Health = { status: string; sumber: string };

// Halaman pemeriksaan setup. Kirim screenshot halaman ini ke pewawancara sebelum sesi.
export default function Beranda() {
  const [health, setHealth] = useState<Health | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  useEffect(() => {
    apiGet<Health>("/health")
      .then(setHealth)
      .catch((e: unknown) => setGalat(e instanceof ApiError ? e.message : String(e)));
  }, []);

  const semuaOk = health?.status === "ok" && health.sumber === "ok";

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold">Pemeriksaan setup</h1>
      {galat ? (
        <Alert varian="galat" judul="Warehouse-service tidak bisa dihubungi">
          {galat} (alamat: {API_URL})
        </Alert>
      ) : !health ? (
        <Skeleton className="h-28" />
      ) : (
        <>
          <ul className="space-y-2 rounded-md border border-slate-200 bg-white p-4 text-sm">
            <li>Frontend (Next.js, port 3000): ok</li>
            <li>Warehouse-service (Go, port 8000): {health.status}</li>
            <li>Sumber pesanan (simulasi, port 8001): {health.sumber}</li>
          </ul>
          {semuaOk ? (
            <Alert judul="Starter OK">Kirim screenshot halaman ini ke pewawancara. Sampai jumpa di sesi live coding.</Alert>
          ) : (
            <Alert varian="peringatan" judul="Belum lengkap">
              Sumber pesanan belum bisa dijangkau. Pastikan backend dijalankan dengan `make backend`.
            </Alert>
          )}
        </>
      )}
    </div>
  );
}

"use client";

import { useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ApiError, apiGet, apiPost } from "@/lib/api";
import { validasiDaftarPesanan, validasiHasilAmbil } from "@/lib/pesanan";
import type { Pesanan } from "@/lib/types";
import { BATAS_WAKTU_MS, useMuat } from "@/lib/use-muat";

async function ambilDaftar(_: null, signal: AbortSignal) {
  return validasiDaftarPesanan(await apiGet<unknown>("/pesanan", { signal }));
}

type Pesan = { berhasil: boolean; isi: string };

export default function PesananPage() {
  const { hasil, memuat, kunci, muat } = useMuat<null, Pesanan[]>(null, ambilDaftar);
  const [diproses, setDiproses] = useState<string | null>(null);
  const [pesan, setPesan] = useState<Pesan | null>(null);

  // Satu proses pada satu waktu: mengambil, lalu memuat ulang daftar.
  const sibuk = memuat || diproses !== null;

  async function ambil(orderID: string) {
    if (!kunci()) return;
    setDiproses(orderID);
    setPesan(null);
    // POST tidak dibatalkan saat pindah halaman: membatalkan di browser tidak
    // membatalkan proses di server. Batas waktu hanya supaya tombol tidak terkunci.
    const pembatal = new AbortController();
    const pewaktu = setTimeout(() => pembatal.abort(), BATAS_WAKTU_MS);
    try {
      const data = await apiPost<unknown>(`/pesanan/${encodeURIComponent(orderID)}/ambil`, undefined, {
        signal: pembatal.signal,
      });
      validasiHasilAmbil(data, orderID);
      setPesan({ berhasil: true, isi: `Pesanan ${orderID} mulai diambil.` });
    } catch (e: unknown) {
      // Ditolak server (4xx) berarti pasti gagal. Selain itu hasilnya belum pasti.
      const ditolak = e instanceof ApiError && e.status >= 400 && e.status < 500;
      const sebab = pembatal.signal.aborted ? "Backend terlalu lama membalas." : e instanceof Error ? e.message : String(e);
      setPesan({
        berhasil: false,
        isi: ditolak ? sebab : `${orderID}: ${sebab} Periksa daftar di bawah sebelum mencoba lagi.`,
      });
    } finally {
      clearTimeout(pewaktu);
      // Berhasil atau gagal, daftar dari server yang menjadi acuan. Tombol tetap
      // terkunci sampai daftar baru datang.
      muat(null);
      setDiproses(null);
    }
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Pesanan siap diambil</h1>
        <Button type="button" varian="garis" disabled={sibuk} onClick={() => kunci() && muat(null)}>
          {memuat ? "Memuat..." : "Muat ulang"}
        </Button>
      </div>

      {pesan && (
        <Alert
          varian={pesan.berhasil ? "info" : "galat"}
          judul={pesan.berhasil ? "Berhasil" : "Pesanan tidak berhasil diambil"}
        >
          {pesan.isi}
        </Alert>
      )}

      {hasil === null ? (
        <Memuat />
      ) : "galat" in hasil ? (
        memuat ? (
          <Memuat />
        ) : (
          <Alert varian="galat" judul="Gagal memuat pesanan">
            {hasil.galat}
          </Alert>
        )
      ) : hasil.data.length === 0 ? (
        memuat ? (
          <Memuat />
        ) : (
          <Alert judul="Tidak ada pesanan yang siap diambil" />
        )
      ) : (
        // Daftar lama tetap tampil (tombol nonaktif) saat memuat ulang, supaya posisi gulir tidak hilang.
        <div aria-busy={memuat} className={memuat ? "opacity-60" : undefined}>
          <p className="mb-2 text-sm text-slate-600">{hasil.data.length} pesanan.</p>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Pesanan</TableHead>
                <TableHead>Barang</TableHead>
                <TableHead className="text-right">Aksi</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {hasil.data.map((p) => (
                <TableRow key={p.order_id}>
                  <TableCell className="whitespace-nowrap font-mono">{p.order_id}</TableCell>
                  <TableCell>
                    <ul>
                      {p.items.map((item, i) => (
                        <li key={i}>
                          {item.qty} × {item.product_name || "(tanpa nama)"}{" "}
                          <span className="font-mono text-slate-500">{item.sku || "(SKU kosong)"}</span>
                        </li>
                      ))}
                    </ul>
                  </TableCell>
                  <TableCell className="text-right">
                    <Button
                      type="button"
                      disabled={sibuk}
                      aria-label={`Ambil pesanan ${p.order_id}`}
                      onClick={() => ambil(p.order_id)}
                    >
                      {diproses === p.order_id ? "Mengambil..." : "Ambil"}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  );
}

function Memuat() {
  return (
    <div role="status" aria-label="Memuat pesanan">
      <Skeleton className="h-64" />
    </div>
  );
}

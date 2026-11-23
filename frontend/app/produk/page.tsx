"use client";

import { useEffect, useState } from "react";
import { Alert } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ApiError, apiGet } from "@/lib/api";
import { DAFTAR_GUDANG, type Produk } from "@/lib/types";

// Contoh halaman daftar yang lengkap: memuat, galat, kosong, dan isi dibedakan.
export default function ProdukPage() {
  const [gudang, setGudang] = useState("");
  const [produk, setProduk] = useState<Produk[] | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  useEffect(() => {
    let batal = false; // abaikan respons lama bila filter sudah berganti
    setProduk(null);
    setGalat(null);
    const query = gudang ? `?gudang=${encodeURIComponent(gudang)}` : "";
    apiGet<Produk[]>(`/produk${query}`)
      .then((data) => {
        if (!batal) setProduk(data);
      })
      .catch((e: unknown) => {
        if (!batal) setGalat(e instanceof ApiError ? e.message : String(e));
      });
    return () => {
      batal = true;
    };
  }, [gudang]);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Master Produk</h1>
        <label className="flex items-center gap-2 text-sm">
          Gudang
          <select
            value={gudang}
            onChange={(e) => setGudang(e.target.value)}
            className="h-9 rounded-md border border-slate-300 bg-white px-2"
          >
            <option value="">Semua</option>
            {DAFTAR_GUDANG.map((g) => (
              <option key={g} value={g}>
                {g}
              </option>
            ))}
          </select>
        </label>
      </div>

      {galat ? (
        <Alert varian="galat" judul="Gagal memuat produk">
          {galat}
        </Alert>
      ) : produk === null ? (
        <Skeleton className="h-64" />
      ) : produk.length === 0 ? (
        <Alert judul="Belum ada produk di gudang ini" />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>SKU</TableHead>
              <TableHead>Nama</TableHead>
              <TableHead>Gudang</TableHead>
              <TableHead>Rak</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {produk.map((p) => (
              <TableRow key={p.sku}>
                <TableCell className="font-mono">{p.sku}</TableCell>
                <TableCell>{p.nama}</TableCell>
                <TableCell>{p.gudang}</TableCell>
                <TableCell className="font-mono">{p.rak}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}

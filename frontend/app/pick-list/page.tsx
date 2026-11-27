"use client";

import { Alert } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { apiGet } from "@/lib/api";
import { validasiPickList } from "@/lib/pick-list";
import { DAFTAR_GUDANG, type Gudang, type PickList } from "@/lib/types";
import { useMuat } from "@/lib/use-muat";

async function ambilPickList(gudang: Gudang | "", signal: AbortSignal) {
  const query = gudang ? `?gudang=${encodeURIComponent(gudang)}` : "";
  return validasiPickList(await apiGet<unknown>(`/pick-list${query}`, { signal }), gudang);
}

export default function PickListPage() {
  const { parameter: gudangDipilih, hasil, memuat, kunci, muat } = useMuat<Gudang | "", PickList>("", ambilPickList);

  function minta(gudang: Gudang | "") {
    if (kunci()) muat(gudang);
  }

  function pilihGudang(nilai: string) {
    const gudang = nilai === "" ? "" : DAFTAR_GUDANG.find((g) => g === nilai);
    if (gudang === undefined) return; // nilai di luar daftar tidak dikirim ke backend
    minta(gudang);
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold">Pick List</h1>
        <div className="flex items-center gap-3">
          <label className="flex items-center gap-2 text-sm">
            Gudang
            <select
              value={gudangDipilih}
              disabled={memuat}
              onChange={(e) => pilihGudang(e.target.value)}
              className="h-9 rounded-md border border-slate-300 bg-white px-2 disabled:opacity-50"
            >
              <option value="">Semua</option>
              {DAFTAR_GUDANG.map((g) => (
                <option key={g} value={g}>
                  {g}
                </option>
              ))}
            </select>
          </label>
          <Button type="button" disabled={memuat} onClick={() => minta(gudangDipilih)}>
            {memuat ? "Memuat..." : "Muat ulang"}
          </Button>
        </div>
      </div>

      {hasil === null || memuat ? (
        <div role="status" aria-label="Memuat pick list">
          <Skeleton className="h-64" />
        </div>
      ) : "galat" in hasil ? (
        <Alert varian="galat" judul="Gagal memuat pick list">
          {hasil.galat}
        </Alert>
      ) : (
        <IsiPickList data={hasil.data} />
      )}
    </div>
  );
}

function IsiPickList({ data }: { data: PickList }) {
  const { gudang, jumlah_pesanan, rak, tak_terpetakan } = data;
  return (
    <div className="space-y-4">
      <p className="text-sm text-slate-600">{jumlah_pesanan} pesanan siap diambil (semua gudang).</p>

      {tak_terpetakan.length > 0 && (
        <Alert varian="peringatan" judul={`${tak_terpetakan.length} baris pesanan tidak bisa ditentukan raknya`}>
          <p>Barang ini tidak masuk daftar rak. Periksa pesanannya. Berlaku untuk semua gudang.</p>
          <ul className="mt-2 list-disc space-y-1 pl-5">
            {tak_terpetakan.map((t, i) => (
              <li key={`${t.order_id}-${i}`}>
                <span className="font-mono">{t.order_id}</span>: {t.product_name || "(tanpa nama)"}, SKU{" "}
                <span className="font-mono">{t.sku || "(kosong)"}</span>, qty {t.qty}
              </li>
            ))}
          </ul>
        </Alert>
      )}

      {rak.length === 0 ? (
        <Alert judul={`Tidak ada barang untuk diambil dari rak${gudang ? ` di gudang ${gudang}` : ""}`} />
      ) : (
        rak.map((r) => (
          <section key={r.rak} className="space-y-2">
            <h2 className="font-mono text-lg font-semibold">{r.rak}</h2>
            <Table className="table-fixed">
              <TableHeader>
                <TableRow>
                  <TableHead className="w-32">SKU</TableHead>
                  <TableHead>Nama</TableHead>
                  <TableHead className="w-20 text-right">Qty</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {r.barang.map((b) => (
                  <TableRow key={b.sku}>
                    <TableCell className="font-mono">{b.sku}</TableCell>
                    <TableCell>{b.nama}</TableCell>
                    <TableCell className="text-right font-semibold tabular-nums">{b.qty}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </section>
        ))
      )}
    </div>
  );
}

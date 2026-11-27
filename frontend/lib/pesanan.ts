// Validasi respons GET /pesanan dan POST /pesanan/:id/ambil.
import type { Pesanan } from "./types";
import { bulat, daftar, type Objek, objek, teks, teksBerisi } from "./validasi";

const itemSah = (i: Objek) => teks(i.sku) && teks(i.product_name) && bulat(i.qty);
const pesananSah = (p: Objek) => teksBerisi(p.order_id) && teksBerisi(p.status) && daftar(p.items, itemSah);

export function validasiDaftarPesanan(data: unknown): Pesanan[] {
  const sah =
    daftar(data, (p) => pesananSah(p) && p.status === "APPROVED") &&
    // order_id ganda akan membuat tombol dan hasilnya tertukar.
    new Set((data as Pesanan[]).map((p) => p.order_id)).size === (data as Pesanan[]).length;
  if (!sah) throw new Error("Data pesanan dari backend tidak sesuai format.");
  return data as Pesanan[];
}

/** Memastikan yang dinyatakan diambil adalah pesanan yang diminta. */
export function validasiHasilAmbil(data: unknown, orderID: string): void {
  if (!objek(data) || data.order_id !== orderID || data.status !== "PICKING") {
    throw new Error("Balasan backend tidak sesuai format, jadi hasil pengambilan belum pasti.");
  }
}

// Validasi respons GET /pick-list sebelum ditampilkan.
// Picker mengambil persis sebanyak angka di layar, jadi data yang bentuknya salah
// harus menjadi galat, bukan tampil sebagian atau terlihat seperti daftar kosong.
import type { PickList } from "./types";
import { bulat, daftar, type Objek, objek, teks, teksBerisi } from "./validasi";

const barangSah = (b: Objek) => teksBerisi(b.sku) && teks(b.nama) && bulat(b.qty) && b.qty > 0;

const rakSah = (r: Objek) =>
  teksBerisi(r.rak) && Array.isArray(r.barang) && r.barang.length > 0 && daftar(r.barang, barangSah);

// qty baris tak terpetakan boleh < 1: justru qty tidak sah termasuk alasan masuk daftar ini.
const takTerpetakanSah = (t: Objek) =>
  teksBerisi(t.order_id) && teks(t.sku) && teks(t.product_name) && bulat(t.qty);

/** Mengembalikan data bila sah dan sesuai gudang yang diminta; selain itu melempar Error. */
export function validasiPickList(data: unknown, gudang: string): PickList {
  const sah =
    objek(data) &&
    data.gudang === gudang &&
    bulat(data.jumlah_pesanan) &&
    data.jumlah_pesanan >= 0 &&
    daftar(data.rak, rakSah) &&
    daftar(data.tak_terpetakan, takTerpetakanSah);
  if (!sah) {
    throw new Error("Data pick list dari backend tidak sesuai format. Jangan dipakai untuk mengambil barang.");
  }
  return data as unknown as PickList;
}

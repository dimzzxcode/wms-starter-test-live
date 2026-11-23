export type Gudang = "Utama" | "Packing" | "Pangan";

export const DAFTAR_GUDANG: Gudang[] = ["Utama", "Packing", "Pangan"];

export type Produk = {
  sku: string;
  nama: string;
  gudang: Gudang;
  rak: string;
};

export type Gudang = "Utama" | "Packing" | "Pangan";

export const DAFTAR_GUDANG: Gudang[] = ["Utama", "Packing", "Pangan"];

export type PickList = {
  gudang: Gudang | "";
  jumlah_pesanan: number;
  rak: { rak: string; barang: { sku: string; nama: string; qty: number }[] }[];
  tak_terpetakan: { order_id: string; sku: string; product_name: string; qty: number }[];
};

export type Pesanan = {
  order_id: string;
  status: string;
  items: { sku: string; product_name: string; qty: number }[];
};

export type Produk = {
  sku: string;
  nama: string;
  gudang: Gudang;
  rak: string;
};

// Pemeriksa bentuk data dari backend.
export type Objek = Record<string, unknown>;

export const objek = (v: unknown): v is Objek => typeof v === "object" && v !== null && !Array.isArray(v);
export const teks = (v: unknown): v is string => typeof v === "string";
export const teksBerisi = (v: unknown) => teks(v) && v !== "";
export const bulat = (v: unknown): v is number => Number.isSafeInteger(v);
export const daftar = (v: unknown, sah: (isi: Objek) => boolean) =>
  Array.isArray(v) && v.every((isi: unknown) => objek(isi) && sah(isi));

// Menggabungkan className, membuang nilai kosong.
export function cn(...kelas: (string | false | null | undefined)[]): string {
  return kelas.filter(Boolean).join(" ");
}

# Catatan

## Status

| Bagian | Status |
|---|---|
| Wajib 1: `GET /pick-list` | selesai |
| Wajib 2: halaman `/pick-list` | selesai |
| Stretch: `POST /pesanan/:id/ambil` | selesai, beserta halaman `/pesanan` |

## Pengambilan pesanan

- Sumber tidak punya endpoint tulis, jadi status `PICKING` disimpan di memori warehouse.
  **Hilang saat restart**, dan hanya benar untuk satu instance warehouse.
- Satu `order_id` hanya bisa berhasil sekali: pemeriksaan dan penandaan terjadi dalam satu mutex.
- Balasan: `200` `{order_id, status: "PICKING", items}`; `404` tidak ditemukan; `409` sudah
  diambil, belum disetujui, atau dibatalkan; `502` sumber gagal (pesanan tidak ditandai).
- Status dibaca dari sumber tepat sebelum menandai. Pembatalan yang terjadi di sumber sesudahnya
  tidak terdeteksi, dan tidak ada fitur batal ambil.
- Pesanan dengan barang tak terpetakan tetap bisa diambil (statusnya siap diambil). Setelah itu
  peringatannya hilang dari pick list.
- Tambahan di luar soal: `GET /pesanan` (pesanan siap diambil) untuk halaman `/pesanan`.
- Halaman `/pesanan`: satu proses pada satu waktu. Semua tombol nonaktif sampai `POST` selesai
  dan daftar dimuat ulang. Bila hasil belum pasti (batas waktu, koneksi putus), pengguna diminta
  memeriksa daftar.
- Tidak ada pembaruan otomatis: tab lain yang sudah terbuka baru berubah setelah dimuat ulang.

## Asumsi

- "Siap diambil" = status `APPROVED`. Semua halaman sumber dibaca (`page_size=100`).
- Bila sumber tidak terjangkau, membalas galat, tidak sesuai kontrak, mengirim pesanan ganda,
  atau jumlah pesanan tidak cocok dengan `total` halaman terakhir, responsnya `502`. Tidak ada
  percobaan ulang otomatis.
- Pergeseran data antar halaman tidak selalu terdeteksi: satu pesanan bisa terlewat tanpa galat
  bila pesanan siap diambil lebih dari 100 dan berubah saat dibaca. Data contoh (85) tidak
  terdampak.
- SKU dicocokkan persis (huruf besar/kecil dibedakan, spasi tidak dibuang). `product_name` tidak
  pernah dipakai untuk menebak SKU.
- SKU bundle diurai menjadi isinya: qty pesanan dikali qty isi.
- Baris masuk `tak_terpetakan` bila SKU kosong atau tidak dikenal, atau bila `qty < 1`
  (kontrak tidak membahasnya; ditampilkan supaya tidak hilang diam-diam).
- `tak_terpetakan` ditulis per baris pesanan (tidak digabung) dan tidak ikut disaring gudang.
- Filter gudang berlaku per produk, jadi satu bundle bisa terbagi ke dua gudang.
- `jumlah_pesanan` menghitung semua pesanan siap diambil, termasuk yang hanya berisi barang
  tak terpetakan.
- Nama barang di rak berasal dari master produk, bukan dari marketplace.

## Perilaku halaman `/pick-list`

- Satu permintaan pada satu waktu: selama memuat, tombol "Muat ulang" dan pilihan gudang nonaktif.
  Klik beruntun dikunci seketika, sebelum tombol sempat dirender nonaktif.
- Respons permintaan yang sudah digantikan (atau setelah halaman ditutup) dibatalkan dan diabaikan.
  Data lama tidak ditampilkan saat memuat.
- Batas waktu 15 detik supaya tombol tidak terkunci selamanya.
- Respons divalidasi (`frontend/lib/pick-list.ts`). Bentuk salah atau gudang tidak cocok tampil
  sebagai galat.
- Tidak ada pembaruan otomatis; picker menekan "Muat ulang".

## Bagaimana tahu hasilnya benar

Frontend: `npm run typecheck` dan `npm run build` lulus. Perilaku halaman diuji di Chrome headless
(skrip sekali pakai, di luar repo) dengan respons backend yang ditunda, digagalkan, dan dirusak.
Frontend belum punya test otomatis di repo.

Pengambilan pesanan: test 100 pemanggil bersamaan (tepat satu berhasil), test gabungan app
lengkap, 50 `POST` bersamaan ke server sungguhan (1 × `200`, 49 × `409`), dan uji tombol di
Chrome headless. `go test -race` belum dijalankan karena tidak ada kompiler C (`gcc`).

Backend:

1. `go test ./...`: paginasi (0, 1, 100, 101, 250 pesanan), sumber bermasalah, penjumlahan,
   SKU berulang, bundle, barang tak terpetakan, filter gudang, urutan, bentuk JSON kosong.
2. Hasil HTTP pada data contoh dibandingkan dengan hitungan terpisah (skrip sekali pakai, di luar
   repo) dari berkas data. Cocok persis untuk tanpa filter dan ketiga gudang:

   | Filter | Rak | Total qty |
   |---|---|---|
   | semua | 9 | 297 |
   | Utama | 2 | 70 |
   | Packing | 5 | 181 |
   | Pangan | 2 | 46 |

   `jumlah_pesanan` 85. Tak terpetakan: SO-2611-0025 (SKU kosong), SO-2611-0053 (`SRM-99`),
   SO-2611-0128 (SKU kosong). 70 + 181 + 46 = 297.

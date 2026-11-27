# WMS Starter

Starter untuk sesi live coding. Sistemnya miniatur warehouse management system (WMS):
gudang menyimpan barang di rak, pesanan marketplace masuk dari service lain, dan
warehouse-service membantu picker mengambil barang.

## Yang perlu dilakukan SEBELUM sesi

1. Pasang **Go 1.22+** dan **Node.js 20.9+**.
2. Jalankan:

   ```bash
   make install
   make run
   ```

3. Buka http://localhost:3000. Bila muncul **"Starter OK"**, kirim screenshot halaman itu ke pewawancara.
4. Siapkan tool AI yang biasa kamu pakai (Claude Code, Cursor, Copilot, ChatGPT, dll). Saat sesi
   kamu akan share seluruh layar, jadi pastikan tool itu terlihat di layar.

Soal live coding diberikan saat sesi, tidak sekarang. Kamu boleh membaca-baca starter ini sebelumnya.

### Tanpa make (mis. Windows)

Dua terminal:

```bash
# terminal 1
cd backend
go run ./cmd/server

# terminal 2
cd frontend
npm install
npm run dev
```

## Peta sistem

```
Browser ──► frontend (Next.js, :3000)
              │  fetch
              ▼
           warehouse-service (Go + Fiber, :8000)   ◄── kamu bekerja di sini
              │  HTTP
              ▼
           sumber pesanan (simulasi service lain, :8001)
```

## Struktur folder

```
backend/
  cmd/server/          menjalankan warehouse-service (:8000) dan simulasi sumber (:8001)
  internal/config/     konfigurasi dari environment
  internal/httpx/      bentuk respons seragam {"data": ...} / {"error": ...}
  internal/master/     master produk dan bundle (dibaca dari data/)
  internal/produk/     CONTOH fitur lengkap: handler -> service -> repository + test
  internal/pesanan/    client HTTP ke sumber pesanan (semua halaman, satu pesanan)
  internal/picklist/   GET /pick-list: gabung qty, urai bundle, kelompokkan per rak
  internal/pengambilan/ GET /pesanan dan POST /pesanan/:id/ambil (status disimpan di memori)
  internal/warehouse/  merakit app: middleware dan pendaftaran rute
  internal/sumber/     SIMULASI service lain. Jangan diubah, jangan diimpor.
  data/
    produk.json        master produk: SKU, nama, gudang, rak (satu produk = satu gudang + satu rak)
    bundle.json        paket (bundle): satu SKU penjualan yang berisi beberapa produk
    orders.json        hanya dibaca simulasi sumber; warehouse membacanya lewat HTTP
frontend/
  app/                 halaman (Beranda, Produk = contoh halaman daftar, Pick List, Pesanan)
  components/ui/       Button, Table, Skeleton, Alert
  lib/api.ts           helper fetch ke warehouse-service
  lib/use-muat.ts      muat data: satu permintaan pada satu waktu, batal, batas waktu
  lib/validasi.ts      pemeriksa bentuk data (dipakai pick-list.ts dan pesanan.ts)
docs/
  KONTRAK-SUMBER.md    kontrak API sumber pesanan
```

## Endpoint yang sudah ada

- `GET http://localhost:8000/health`: warehouse hidup + apakah sumber terjangkau
- `GET http://localhost:8000/produk?gudang=Packing`: master produk (gudang: `Utama`, `Packing`, `Pangan`)
- `GET http://localhost:8000/pick-list?gudang=Packing`: daftar ambil per rak (tanpa `gudang` = semua)
- `GET http://localhost:8000/pesanan`: pesanan siap diambil yang belum diambil
- `POST http://localhost:8000/pesanan/:id/ambil`: mulai mengambil satu pesanan (status `PICKING`)
- Sumber pesanan di `:8001`: lihat `docs/KONTRAK-SUMBER.md`

## Yang sudah dikerjakan

Asumsi dan keterbatasan lengkap ada di [CATATAN.md](CATATAN.md).

### 1. Backend pick list (`GET /pick-list`)

- Membaca semua halaman pesanan `APPROVED` lewat HTTP.
- Menjumlahkan qty per SKU, mengurai bundle, mengelompokkan per rak, urut rak lalu SKU.
- Barang dengan SKU kosong atau tidak dikenal, atau qty tidak sah, masuk `tak_terpetakan`.
- `400` untuk gudang tidak dikenal; `502` bila sumber gagal atau datanya terdeteksi tidak lengkap.

### 2. Halaman `/pick-list`

- Daftar per rak, pilihan gudang, peringatan barang tak terpetakan.
- Keadaan memuat, kosong, dan galat dibedakan.
- Tombol nonaktif selama memuat, respons lama diabaikan, respons backend divalidasi.

### 3. Stretch: ambil pesanan

- Hanya pesanan siap diambil yang bisa diambil: `404` tidak ditemukan, `409` ditolak.
- Satu pesanan hanya bisa berhasil diambil sekali, juga saat permintaan datang bersamaan.
- Pesanan yang sudah diambil hilang dari pick list.
- Halaman `/pesanan` dengan tombol "Ambil": satu proses pada satu waktu.
- `GET /pesanan` adalah tambahan di luar soal, untuk kebutuhan halaman tersebut.

Keterbatasan utama: status pengambilan disimpan di memori, jadi **hilang saat backend di-restart**.

## Peran dan cara pengerjaan

Dalam skenario soal, saya developer yang mengerjakan warehouse-service dan frontend. Sumber
pesanan (`internal/sumber`) milik tim lain dan tidak diubah.

Proyek ini dikerjakan dengan bantuan tool AI (Claude Code):

| Peran saya | Dikerjakan AI |
|---|---|
| Menentukan urutan kerja: pick list (backend), halaman, lalu stretch | Membaca kode dan merancang solusi |
| Menetapkan syarat: tanpa race condition, validasi, data konsisten, tombol nonaktif selama proses | Menulis kode dan test |
| Mengarahkan dan meninjau hasil | Menjalankan test Go, uji ke server, dan uji Chrome headless; menulis dokumentasi |

## Cara tes

Perintah di bawah memakai PowerShell. Di Git Bash, tulis `curl` tanpa `.exe`.

### Test otomatis

Dari folder utama:

```powershell
cd backend
go vet ./...
go test ./... -count=1

cd ../frontend
npm run typecheck
npm run build
```

Test backend mencakup paginasi, sumber bermasalah, perhitungan pick list, penolakan pengambilan,
dan 100 pengambilan bersamaan (tepat satu berhasil). Frontend belum punya test otomatis.

### Tes manual API

Restart backend dulu supaya semua pesanan kembali ke keadaan awal.

```powershell
# Pick list: 85 pesanan, 9 rak, total qty 297, 3 baris tak terpetakan
curl.exe -i "http://localhost:8000/pick-list"
curl.exe -i "http://localhost:8000/pick-list?gudang=Packing"   # 5 rak, total qty 181
curl.exe -i "http://localhost:8000/pick-list?gudang=Sebelah"   # 400

# Pengambilan
curl.exe -i -X POST http://localhost:8000/pesanan/SO-2611-0001/ambil   # 200
curl.exe -i -X POST http://localhost:8000/pesanan/SO-2611-0001/ambil   # 409 sudah diambil
curl.exe -i -X POST http://localhost:8000/pesanan/SO-2611-0004/ambil   # 409 belum disetujui
curl.exe -i -X POST http://localhost:8000/pesanan/SO-2611-0035/ambil   # 409 dibatalkan
curl.exe -i -X POST http://localhost:8000/pesanan/SO-9999/ambil        # 404

# 20 permintaan serentak: 1 x 200 dan 19 x 409
$a = 1..20 | ForEach-Object { "-o"; "NUL"; "http://localhost:8000/pesanan/SO-2611-0002/ambil" }
curl.exe -s -Z --parallel-immediate -X POST -w "%{http_code}\n" $a | Group-Object -NoElement
```

### Tes manual di browser

Buka DevTools (F12), tab Network, pilih throttling Slow 4G.

| Halaman | Langkah | Hasil yang diharapkan |
|---|---|---|
| `/pick-list` | Ganti gudang | Rak sesuai gudang, peringatan tak terpetakan tetap ada |
| `/pick-list` | Klik "Muat ulang" berkali-kali | Satu permintaan baru; tombol nonaktif sampai selesai |
| `/pesanan` | Klik "Ambil" berkali-kali | Satu `POST`; semua tombol nonaktif sampai daftar dimuat ulang |
| `/pesanan` | Ambil pesanan yang sama dari dua tab | Tab kedua menampilkan "sudah diambil" |
| `/pick-list`, `/pesanan` | Matikan backend, muat ulang | Pesan galat, bukan daftar kosong |

## Perintah lain

```bash
make test        # go test ./... di backend
```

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
  internal/warehouse/  merakit app: middleware dan pendaftaran rute
  internal/sumber/     SIMULASI service lain. Jangan diubah, jangan diimpor.
  data/
    produk.json        master produk: SKU, nama, gudang, rak (satu produk = satu gudang + satu rak)
    bundle.json        paket (bundle): satu SKU penjualan yang berisi beberapa produk
    orders.json        hanya dibaca simulasi sumber; warehouse membacanya lewat HTTP
frontend/
  app/                 halaman (Beranda, Produk = contoh halaman daftar, Pick List)
  components/ui/       Button, Table, Skeleton, Alert
  lib/api.ts           helper fetch ke warehouse-service
docs/
  KONTRAK-SUMBER.md    kontrak API sumber pesanan
```

## Endpoint yang sudah ada

- `GET http://localhost:8000/health`: warehouse hidup + apakah sumber terjangkau
- `GET http://localhost:8000/produk?gudang=Packing`: master produk (gudang: `Utama`, `Packing`, `Pangan`)
- Sumber pesanan di `:8001`: lihat `docs/KONTRAK-SUMBER.md`

## Perintah lain

```bash
make test        # go test ./... di backend
```

# Kontrak API Sumber Pesanan

Sumber pesanan adalah **service lain** (di sistem asli: integration-service, yang menerima
pesanan dari Shopee, TikTok, dan Lazada). Di starter ini ia disimulasikan di port `8001`
oleh `backend/internal/sumber`.

Aturan main:

- Warehouse-service mengambil pesanan **hanya lewat HTTP** ke `SUMBER_URL`
  (bawaan `http://localhost:8001`).
- Jangan mengubah `internal/sumber` atau `data/orders.json`, dan jangan mengimpornya dari kode warehouse.

## Bentuk respons

Sukses: `{"data": ...}`. Gagal: `{"error": "pesan"}` dengan status HTTP 4xx/5xx.

## `GET /orders`

Daftar pesanan, urut menurut `order_id`. **Berpaginasi.**

| Query | Wajib | Keterangan |
|---|---|---|
| `page` | tidak | halaman, mulai dari 1. Bawaan `1`. |
| `page_size` | tidak | jumlah per halaman. Bawaan `25`, **maksimum `100`**: nilai lebih besar dipotong jadi 100. |
| `status` | tidak | saring satu status: `NEW`, `APPROVED`, `PICKING`, `CANCELLED`. |

Contoh: `GET /orders?page=1&page_size=25`

```json
{
  "data": {
    "orders": [
      {
        "order_id": "SO-2611-0001",
        "channel": "shopee",
        "status": "APPROVED",
        "created_at": "2026-11-23T06:01:00+07:00",
        "items": [
          { "sku": "SRM-01", "product_name": "Serum Vitamin C 20ml", "qty": 2 }
        ]
      }
    ],
    "page": 1,
    "page_size": 25,
    "total": 130
  }
}
```

- `total` = jumlah seluruh pesanan yang cocok dengan filter (bukan jumlah di halaman ini).
- Halaman di luar jangkauan membalas `orders: []` dengan `total` tetap terisi.
- `sku` dan `product_name` dikirim apa adanya dari marketplace.

### Arti status

| Status | Arti |
|---|---|
| `NEW` | pesanan masuk, belum disetujui admin |
| `APPROVED` | sudah disetujui, **siap diambil** dari rak |
| `PICKING` | sedang diambil oleh picker |
| `CANCELLED` | dibatalkan pembeli atau admin |

## `GET /orders/:order_id`

Satu pesanan. `404` bila tidak ada.

```json
{ "data": { "order_id": "SO-2611-0001", "channel": "shopee", "status": "APPROVED", "created_at": "...", "items": [] } }
```

## `GET /health`

`{"data": {"status": "ok"}}`

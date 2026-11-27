// Package pesanan memanggil sumber pesanan lewat HTTP, sesuai docs/KONTRAK-SUMBER.md.
package pesanan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// StatusSiapDiambil adalah status pesanan yang sudah disetujui dan siap diambil dari rak.
const StatusSiapDiambil = "APPROVED"

// StatusDiambil adalah status pesanan yang sedang diambil picker.
const StatusDiambil = "PICKING"

const ukuranHalaman = 100 // maksimum yang diizinkan sumber

// ErrTidakDitemukan berarti sumber tidak punya pesanan dengan order_id itu.
var ErrTidakDitemukan = errors.New("pesanan tidak ditemukan")

type Item struct {
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
}

type Pesanan struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
	Items   []Item `json:"items"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

type halaman struct {
	Orders []Pesanan `json:"orders"`
	Total  *int      `json:"total"`
}

// SiapDiambil mengambil SEMUA pesanan siap diambil, dari semua halaman.
// Galat bila hasil terdeteksi tidak lengkap. Pergeseran data antar halaman tidak
// selalu terdeteksi (lihat CATATAN.md).
func (c *Client) SiapDiambil(ctx context.Context) ([]Pesanan, error) {
	hasil := []Pesanan{}
	sudah := map[string]bool{}
	for nomor := 1; ; nomor++ {
		h, err := c.ambilHalaman(ctx, nomor)
		if err != nil {
			return nil, fmt.Errorf("ambil pesanan halaman %d: %w", nomor, err)
		}
		for _, p := range h.Orders {
			if p.OrderID == "" || p.Status != StatusSiapDiambil {
				return nil, fmt.Errorf("sumber mengirim pesanan tidak sah: order_id %q, status %q", p.OrderID, p.Status)
			}
			// Pesanan yang sama di dua halaman berarti data bergeser; jangan dihitung dua kali.
			if sudah[p.OrderID] {
				return nil, fmt.Errorf("daftar pesanan berubah saat dibaca: %s muncul dua kali", p.OrderID)
			}
			sudah[p.OrderID] = true
			hasil = append(hasil, p)
		}
		if len(h.Orders) == 0 || len(hasil) >= *h.Total {
			if len(hasil) != *h.Total {
				return nil, fmt.Errorf("daftar pesanan tidak lengkap: dapat %d dari %d", len(hasil), *h.Total)
			}
			return hasil, nil
		}
	}
}

// Cari mengambil satu pesanan apa pun statusnya. ErrTidakDitemukan bila tidak ada.
func (c *Client) Cari(ctx context.Context, orderID string) (Pesanan, error) {
	var p *Pesanan
	if err := c.get(ctx, "/orders/"+url.PathEscape(orderID), &p); err != nil {
		return Pesanan{}, fmt.Errorf("cari pesanan: %w", err)
	}
	if p == nil || p.OrderID != orderID || p.Status == "" {
		return Pesanan{}, fmt.Errorf("respons sumber tidak sesuai kontrak untuk pesanan %q", orderID)
	}
	return *p, nil
}

func (c *Client) ambilHalaman(ctx context.Context, nomor int) (*halaman, error) {
	var h *halaman
	path := "/orders?status=" + StatusSiapDiambil +
		"&page=" + strconv.Itoa(nomor) + "&page_size=" + strconv.Itoa(ukuranHalaman)
	if err := c.get(ctx, path, &h); err != nil {
		// Daftar pesanan seharusnya selalu ada; 404 di sini adalah sumber yang salah.
		if errors.Is(err, ErrTidakDitemukan) {
			return nil, fmt.Errorf("sumber membalas HTTP %d", http.StatusNotFound)
		}
		return nil, err
	}
	if h == nil || h.Orders == nil || h.Total == nil {
		return nil, fmt.Errorf("respons sumber tidak sesuai kontrak: data.orders atau data.total tidak ada")
	}
	return h, nil
}

// get memanggil sumber dan mengurai field "data" ke tujuan.
func (c *Client) get(ctx context.Context, path string, tujuan any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrTidakDitemukan
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sumber membalas HTTP %d", resp.StatusCode)
	}
	body := struct {
		Data any `json:"data"`
	}{Data: tujuan}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return fmt.Errorf("urai respons: %w", err)
	}
	return nil
}

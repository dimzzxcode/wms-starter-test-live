// Package master memegang master produk dan bundle (hanya-baca, dimuat sekali saat start).
//
// Di sistem asli data ini milik Master Lokasi: satu produk = satu gudang + satu rak tetap.
// Satu rak boleh berisi lebih dari satu produk.
package master

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

const (
	GudangUtama   = "Utama"
	GudangPacking = "Packing"
	GudangPangan  = "Pangan"
)

var DaftarGudang = []string{GudangUtama, GudangPacking, GudangPangan}

func GudangDikenal(g string) bool {
	for _, d := range DaftarGudang {
		if d == g {
			return true
		}
	}
	return false
}

type Produk struct {
	SKU    string `json:"sku"`
	Nama   string `json:"nama"`
	Gudang string `json:"gudang"`
	Rak    string `json:"rak"`
}

type IsiBundle struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

// Bundle adalah SKU penjualan yang berisi beberapa produk (paket).
type Bundle struct {
	SKU  string      `json:"sku"`
	Nama string      `json:"nama"`
	Isi  []IsiBundle `json:"isi"`
}

type Repository struct {
	produk []Produk
	perSKU map[string]Produk
	bundle map[string]Bundle
}

// Muat membaca produk.json dan bundle.json dari folder data.
func Muat(dir string) (*Repository, error) {
	var produk []Produk
	if err := bacaJSON(filepath.Join(dir, "produk.json"), &produk); err != nil {
		return nil, err
	}
	var bundle []Bundle
	if err := bacaJSON(filepath.Join(dir, "bundle.json"), &bundle); err != nil {
		return nil, err
	}
	return Baru(produk, bundle)
}

// Baru merakit Repository dari data di memori (dipakai Muat dan test).
func Baru(produk []Produk, bundle []Bundle) (*Repository, error) {
	r := &Repository{perSKU: map[string]Produk{}, bundle: map[string]Bundle{}}
	for _, p := range produk {
		if p.SKU == "" || p.Rak == "" || !GudangDikenal(p.Gudang) {
			return nil, fmt.Errorf("produk tidak sah: %+v", p)
		}
		r.perSKU[p.SKU] = p
	}
	for _, b := range bundle {
		for _, isi := range b.Isi {
			if _, ok := r.perSKU[isi.SKU]; !ok || isi.Qty < 1 {
				return nil, fmt.Errorf("isi bundle %s tidak sah: %+v", b.SKU, isi)
			}
		}
		r.bundle[b.SKU] = b
	}
	r.produk = append([]Produk(nil), produk...)
	sort.Slice(r.produk, func(i, j int) bool { return r.produk[i].SKU < r.produk[j].SKU })
	return r, nil
}

// SemuaProduk mengembalikan salinan, urut menurut SKU.
func (r *Repository) SemuaProduk() []Produk {
	return append([]Produk(nil), r.produk...)
}

func (r *Repository) CariProduk(sku string) (Produk, bool) {
	p, ok := r.perSKU[sku]
	return p, ok
}

func (r *Repository) CariBundle(sku string) (Bundle, bool) {
	b, ok := r.bundle[sku]
	return b, ok
}

func bacaJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("baca %s: %w", path, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("urai %s: %w", path, err)
	}
	return nil
}

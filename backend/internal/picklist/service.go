// Package picklist menggabungkan barang dari semua pesanan siap diambil menjadi
// satu daftar per rak.
package picklist

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"wms-starter/internal/master"
	"wms-starter/internal/pesanan"
)

var (
	ErrGudangTidakDikenal = errors.New("gudang tidak dikenal")
	ErrSumberGagal        = errors.New("sumber pesanan gagal")
)

// SumberPesanan memberi semua pesanan siap diambil, lengkap atau galat.
type SumberPesanan interface {
	SiapDiambil(ctx context.Context) ([]pesanan.Pesanan, error)
}

type Barang struct {
	SKU  string `json:"sku"`
	Nama string `json:"nama"`
	Qty  int    `json:"qty"`
}

type Rak struct {
	Rak    string   `json:"rak"`
	Barang []Barang `json:"barang"`
}

// TakTerpetakan adalah satu baris pesanan yang raknya tidak bisa ditentukan.
type TakTerpetakan struct {
	OrderID     string `json:"order_id"`
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
}

type PickList struct {
	Gudang        string          `json:"gudang"`
	JumlahPesanan int             `json:"jumlah_pesanan"`
	Rak           []Rak           `json:"rak"`
	TakTerpetakan []TakTerpetakan `json:"tak_terpetakan"`
}

type Service struct {
	repo   *master.Repository
	sumber SumberPesanan
}

func NewService(repo *master.Repository, sumber SumberPesanan) *Service {
	return &Service{repo: repo, sumber: sumber}
}

// Susun membuat pick list. gudang kosong = semua gudang.
// Filter gudang hanya berlaku untuk rak; jumlah pesanan dan barang tak
// terpetakan selalu mencakup semua pesanan.
func (s *Service) Susun(ctx context.Context, gudang string) (PickList, error) {
	if gudang != "" && !master.GudangDikenal(gudang) {
		return PickList{}, ErrGudangTidakDikenal
	}
	daftar, err := s.sumber.SiapDiambil(ctx)
	if err != nil {
		return PickList{}, fmt.Errorf("%w: %w", ErrSumberGagal, err)
	}

	jumlah := map[string]int{} // SKU produk -> total qty
	takTerpetakan := []TakTerpetakan{}
	for _, p := range daftar {
		for _, item := range p.Items {
			if !s.tambah(jumlah, item) {
				takTerpetakan = append(takTerpetakan, TakTerpetakan{
					OrderID: p.OrderID, SKU: item.SKU, ProductName: item.ProductName, Qty: item.Qty,
				})
			}
		}
	}
	sort.SliceStable(takTerpetakan, func(i, j int) bool {
		return takTerpetakan[i].OrderID < takTerpetakan[j].OrderID
	})

	return PickList{
		Gudang:        gudang,
		JumlahPesanan: len(daftar),
		Rak:           s.perRak(jumlah, gudang),
		TakTerpetakan: takTerpetakan,
	}, nil
}

// tambah memasukkan satu baris pesanan ke jumlah per produk. false berarti
// raknya tidak bisa ditentukan: SKU tidak persis cocok dengan produk atau bundle
// (product_name sengaja tidak dipakai untuk menebak), atau qty tidak sah.
func (s *Service) tambah(jumlah map[string]int, item pesanan.Item) bool {
	if item.Qty < 1 {
		return false
	}
	if _, ok := s.repo.CariProduk(item.SKU); ok {
		jumlah[item.SKU] += item.Qty
		return true
	}
	if b, ok := s.repo.CariBundle(item.SKU); ok && len(b.Isi) > 0 {
		for _, isi := range b.Isi {
			jumlah[isi.SKU] += item.Qty * isi.Qty
		}
		return true
	}
	return false
}

// perRak mengelompokkan jumlah menurut rak: rak urut kode, barang urut SKU.
func (s *Service) perRak(jumlah map[string]int, gudang string) []Rak {
	isiRak := map[string][]Barang{}
	for _, p := range s.repo.SemuaProduk() { // sudah urut SKU
		qty := jumlah[p.SKU]
		if qty == 0 || (gudang != "" && p.Gudang != gudang) {
			continue
		}
		isiRak[p.Rak] = append(isiRak[p.Rak], Barang{SKU: p.SKU, Nama: p.Nama, Qty: qty})
	}
	hasil := []Rak{}
	for kode, barang := range isiRak {
		hasil = append(hasil, Rak{Rak: kode, Barang: barang})
	}
	sort.Slice(hasil, func(i, j int) bool { return hasil[i].Rak < hasil[j].Rak })
	return hasil
}

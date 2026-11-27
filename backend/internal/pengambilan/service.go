// Package pengambilan mencatat pesanan yang sudah mulai diambil picker.
//
// Sumber pesanan tidak punya endpoint tulis, jadi status PICKING disimpan di
// memori warehouse dan menimpa status APPROVED dari sumber.
package pengambilan

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sync"

	"wms-starter/internal/pesanan"
)

var (
	ErrSudahDiambil = errors.New("pesanan sudah diambil")
	ErrSumberGagal  = errors.New("sumber pesanan gagal")
)

// TidakSiapError: pesanan ada di sumber, tetapi statusnya bukan siap diambil.
type TidakSiapError struct{ Status string }

func (e TidakSiapError) Error() string { return "pesanan tidak siap diambil: status " + e.Status }

// Membatasi order_id supaya tidak bisa mengubah path permintaan ke sumber.
var orderIDSah = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type Sumber interface {
	SiapDiambil(ctx context.Context) ([]pesanan.Pesanan, error)
	Cari(ctx context.Context, orderID string) (pesanan.Pesanan, error)
}

type Service struct {
	sumber Sumber

	mu      sync.RWMutex
	diambil map[string]bool // order_id yang sudah diambil
}

func NewService(sumber Sumber) *Service {
	return &Service{sumber: sumber, diambil: map[string]bool{}}
}

// SiapDiambil mengembalikan pesanan siap diambil menurut sumber, dikurangi yang
// sudah diambil.
func (s *Service) SiapDiambil(ctx context.Context) ([]pesanan.Pesanan, error) {
	semua, err := s.sumber.SiapDiambil(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSumberGagal, err)
	}
	// Disaring SETELAH sumber menjawab, dalam satu kunci: pengambilan yang
	// selesai selagi menunggu sumber ikut diperhitungkan.
	s.mu.RLock()
	defer s.mu.RUnlock()
	hasil := []pesanan.Pesanan{}
	for _, p := range semua {
		if !s.diambil[p.OrderID] {
			hasil = append(hasil, p)
		}
	}
	return hasil, nil
}

// Ambil menandai satu pesanan mulai diambil. Untuk satu order_id, hanya satu
// pemanggil yang pernah berhasil, berapa pun yang datang bersamaan.
func (s *Service) Ambil(ctx context.Context, orderID string) (pesanan.Pesanan, error) {
	if !orderIDSah.MatchString(orderID) {
		return pesanan.Pesanan{}, pesanan.ErrTidakDitemukan
	}
	if s.sudahDiambil(orderID) {
		return pesanan.Pesanan{}, ErrSudahDiambil
	}

	// Sumber dipanggil di luar kunci, supaya sumber yang lambat tidak menahan
	// permintaan lain.
	p, err := s.sumber.Cari(ctx, orderID)
	if errors.Is(err, pesanan.ErrTidakDitemukan) {
		return pesanan.Pesanan{}, pesanan.ErrTidakDitemukan
	}
	if err != nil {
		return pesanan.Pesanan{}, fmt.Errorf("%w: %w", ErrSumberGagal, err)
	}
	if p.Status != pesanan.StatusSiapDiambil {
		return pesanan.Pesanan{}, TidakSiapError{Status: p.Status}
	}

	// Periksa lagi dan tandai dalam satu kunci. Inilah yang menjamin satu pemenang.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.diambil[p.OrderID] {
		return pesanan.Pesanan{}, ErrSudahDiambil
	}
	// Kunci map memakai order_id dari respons sumber: string dari parameter rute
	// Fiber menunjuk buffer yang dipakai ulang dan tidak boleh disimpan.
	s.diambil[p.OrderID] = true
	p.Status = pesanan.StatusDiambil
	return p, nil
}

func (s *Service) sudahDiambil(orderID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.diambil[orderID]
}

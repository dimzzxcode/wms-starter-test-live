package produk

import (
	"errors"

	"wms-starter/internal/master"
)

var ErrGudangTidakDikenal = errors.New("gudang tidak dikenal")

type Service struct {
	repo *master.Repository
}

func NewService(repo *master.Repository) *Service {
	return &Service{repo: repo}
}

// Daftar mengembalikan master produk. gudang kosong = semua gudang.
func (s *Service) Daftar(gudang string) ([]master.Produk, error) {
	if gudang != "" && !master.GudangDikenal(gudang) {
		return nil, ErrGudangTidakDikenal
	}
	semua := s.repo.SemuaProduk()
	if gudang == "" {
		return semua, nil
	}
	hasil := []master.Produk{}
	for _, p := range semua {
		if p.Gudang == gudang {
			hasil = append(hasil, p)
		}
	}
	return hasil, nil
}

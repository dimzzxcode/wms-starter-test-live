package pengambilan

import (
	"context"
	"errors"
	"sync"
	"testing"

	"wms-starter/internal/pesanan"
)

type sumberPalsu struct {
	status  map[string]string
	err     error
	sebelum func() // dijalankan di Cari, untuk mengatur urutan permintaan bersamaan
}

func (s *sumberPalsu) Cari(_ context.Context, id string) (pesanan.Pesanan, error) {
	if s.sebelum != nil {
		s.sebelum()
	}
	if s.err != nil {
		return pesanan.Pesanan{}, s.err
	}
	status, ada := s.status[id]
	if !ada {
		return pesanan.Pesanan{}, pesanan.ErrTidakDitemukan
	}
	return pesanan.Pesanan{OrderID: id, Status: status}, nil
}

func (s *sumberPalsu) SiapDiambil(context.Context) ([]pesanan.Pesanan, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []pesanan.Pesanan{{OrderID: "SO-1"}, {OrderID: "SO-2"}}, nil
}

func TestBersamaanHanyaSatuYangBerhasil(t *testing.T) {
	const n = 100
	var tiba sync.WaitGroup
	tiba.Add(n)
	// Semua permintaan ditahan di sumber sampai semuanya lolos pemeriksaan awal,
	// sehingga yang diuji benar-benar pemeriksaan di bawah kunci.
	sumber := &sumberPalsu{status: map[string]string{"SO-1": "APPROVED"}, sebelum: func() {
		tiba.Done()
		tiba.Wait()
	}}
	svc := NewService(sumber)

	hasil := make(chan error, n)
	for range n {
		go func() {
			_, err := svc.Ambil(context.Background(), "SO-1")
			hasil <- err
		}()
	}
	berhasil := 0
	for range n {
		switch err := <-hasil; {
		case err == nil:
			berhasil++
		case !errors.Is(err, ErrSudahDiambil):
			t.Fatalf("galat tak terduga: %v", err)
		}
	}
	if berhasil != 1 {
		t.Fatalf("ingin tepat 1 yang berhasil, dapat %d", berhasil)
	}
}

func TestPesananDiambilHilangDariDaftar(t *testing.T) {
	svc := NewService(&sumberPalsu{status: map[string]string{"SO-1": "APPROVED"}})
	p, err := svc.Ambil(context.Background(), "SO-1")
	if err != nil || p.Status != "PICKING" {
		t.Fatalf("%+v, %v", p, err)
	}
	daftar, err := svc.SiapDiambil(context.Background())
	if err != nil || len(daftar) != 1 || daftar[0].OrderID != "SO-2" {
		t.Fatalf("%+v, %v", daftar, err)
	}
}

func TestSumberGagalTidakMenandai(t *testing.T) {
	sumber := &sumberPalsu{status: map[string]string{"SO-1": "APPROVED"}, err: errors.New("mati")}
	svc := NewService(sumber)
	if _, err := svc.Ambil(context.Background(), "SO-1"); !errors.Is(err, ErrSumberGagal) {
		t.Fatalf("ingin ErrSumberGagal, dapat %v", err)
	}
	sumber.err = nil
	if _, err := svc.Ambil(context.Background(), "SO-1"); err != nil {
		t.Fatalf("percobaan ulang harus berhasil: %v", err)
	}
}

package picklist

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
	"wms-starter/internal/pesanan"
)

type sumberPalsu struct {
	daftar    []pesanan.Pesanan
	err       error
	dipanggil int
}

func (s *sumberPalsu) SiapDiambil(context.Context) ([]pesanan.Pesanan, error) {
	s.dipanggil++
	return s.daftar, s.err
}

func panggil(t *testing.T, sumber SumberPesanan, path string) (int, string) {
	t.Helper()
	// Urutan SKU sengaja tidak searah dengan urutan kode rak.
	repo, err := master.Baru([]master.Produk{
		{SKU: "C-1", Nama: "Produk C", Gudang: master.GudangPacking, Rak: "PK-A01"},
		{SKU: "A-1", Nama: "Produk A", Gudang: master.GudangPacking, Rak: "PK-B01"},
		{SKU: "B-1", Nama: "Produk B", Gudang: master.GudangPacking, Rak: "PK-A01"},
		{SKU: "P-1", Nama: "Produk P", Gudang: master.GudangPangan, Rak: "PG-A01"},
	}, []master.Bundle{
		{SKU: "BDL", Nama: "Paket", Isi: []master.IsiBundle{{SKU: "B-1", Qty: 2}, {SKU: "P-1", Qty: 3}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	Daftarkan(app, NewService(repo, sumber))
	resp, err := app.Test(httptest.NewRequest("GET", path, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func ambil(t *testing.T, sumber SumberPesanan, path string) PickList {
	t.Helper()
	status, body := panggil(t, sumber, path)
	if status != 200 {
		t.Fatalf("status %d: %s", status, body)
	}
	var r struct{ Data PickList }
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	return r.Data
}

func contoh() *sumberPalsu {
	return &sumberPalsu{daftar: []pesanan.Pesanan{
		{OrderID: "SO-1", Items: []pesanan.Item{
			{SKU: "A-1", Qty: 1}, {SKU: "C-1", Qty: 4}, {SKU: "A-1", Qty: 2}, // SKU berulang
		}},
		{OrderID: "SO-2", Items: []pesanan.Item{
			{SKU: "BDL", Qty: 2}, {SKU: "B-1", Qty: 1}, {SKU: "A-1", Qty: 5},
		}},
		{OrderID: "SO-3", Items: []pesanan.Item{
			{SKU: "", ProductName: "Produk A", Qty: 1}, // nama cocok, tetap tidak ditebak
			{SKU: "X-9", ProductName: "Asing", Qty: 2},
			{SKU: "a-1", ProductName: "huruf kecil", Qty: 1},
			{SKU: "C-1", ProductName: "qty nol", Qty: 0},
		}},
	}}
}

var takTerpetakanContoh = []TakTerpetakan{
	{OrderID: "SO-3", SKU: "", ProductName: "Produk A", Qty: 1},
	{OrderID: "SO-3", SKU: "X-9", ProductName: "Asing", Qty: 2},
	{OrderID: "SO-3", SKU: "a-1", ProductName: "huruf kecil", Qty: 1},
	{OrderID: "SO-3", SKU: "C-1", ProductName: "qty nol", Qty: 0},
}

var (
	rakA = Rak{Rak: "PK-A01", Barang: []Barang{{"B-1", "Produk B", 5}, {"C-1", "Produk C", 4}}}
	rakB = Rak{Rak: "PK-B01", Barang: []Barang{{"A-1", "Produk A", 8}}}
	rakP = Rak{Rak: "PG-A01", Barang: []Barang{{"P-1", "Produk P", 6}}}
)

func TestPickList(t *testing.T) {
	kasus := []struct {
		path, gudang string
		rak          []Rak
	}{
		{"/pick-list", "", []Rak{rakP, rakA, rakB}},
		{"/pick-list?gudang=Packing", "Packing", []Rak{rakA, rakB}},
		{"/pick-list?gudang=Pangan", "Pangan", []Rak{rakP}},
		{"/pick-list?gudang=Utama", "Utama", []Rak{}},
	}
	for _, k := range kasus {
		t.Run(k.path, func(t *testing.T) {
			ingin := PickList{Gudang: k.gudang, JumlahPesanan: 3, Rak: k.rak, TakTerpetakan: takTerpetakanContoh}
			if dapat := ambil(t, contoh(), k.path); !reflect.DeepEqual(dapat, ingin) {
				t.Fatalf("\ningin %+v\ndapat %+v", ingin, dapat)
			}
		})
	}
}

func TestKosongBerupaArray(t *testing.T) {
	_, body := panggil(t, &sumberPalsu{}, "/pick-list")
	ingin := `{"data":{"gudang":"","jumlah_pesanan":0,"rak":[],"tak_terpetakan":[]}}`
	if body != ingin {
		t.Fatalf("ingin %s, dapat %s", ingin, body)
	}
}

func TestGudangTidakDikenal(t *testing.T) {
	sumber := contoh()
	status, body := panggil(t, sumber, "/pick-list?gudang=packing")
	if status != 400 || !strings.Contains(body, `"error"`) || !strings.Contains(body, "Utama, Packing, Pangan") {
		t.Fatalf("status %d: %s", status, body)
	}
	if sumber.dipanggil != 0 {
		t.Fatal("sumber tidak perlu dipanggil untuk gudang yang tidak dikenal")
	}
}

func TestSumberGagal(t *testing.T) {
	status, body := panggil(t, &sumberPalsu{err: errors.New("mati")}, "/pick-list")
	if status != 502 || !strings.Contains(body, `"error"`) || strings.Contains(body, `"data"`) {
		t.Fatalf("status %d: %s", status, body)
	}
}

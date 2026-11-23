package produk

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
)

// Contoh test lewat Fiber (app.Test): request HTTP sungguhan tanpa membuka port.
func appUji(t *testing.T) *fiber.App {
	t.Helper()
	repo, err := master.Baru([]master.Produk{
		{SKU: "A-1", Nama: "Produk A", Gudang: master.GudangPacking, Rak: "PK-A01"},
		{SKU: "B-1", Nama: "Produk B", Gudang: master.GudangUtama, Rak: "UT-A01"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler})
	Daftarkan(app, NewService(repo))
	return app
}

func panggil(t *testing.T, app *fiber.App, path string) (int, map[string]json.RawMessage) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest("GET", path, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, body
}

func TestDaftarSemuaGudang(t *testing.T) {
	status, body := panggil(t, appUji(t), "/produk")
	if status != 200 {
		t.Fatalf("status %d", status)
	}
	var produk []master.Produk
	if err := json.Unmarshal(body["data"], &produk); err != nil {
		t.Fatal(err)
	}
	if len(produk) != 2 {
		t.Fatalf("ingin 2 produk, dapat %d", len(produk))
	}
}

func TestDaftarSatuGudang(t *testing.T) {
	_, body := panggil(t, appUji(t), "/produk?gudang=Packing")
	var produk []master.Produk
	if err := json.Unmarshal(body["data"], &produk); err != nil {
		t.Fatal(err)
	}
	if len(produk) != 1 || produk[0].SKU != "A-1" {
		t.Fatalf("ingin hanya A-1, dapat %+v", produk)
	}
}

func TestGudangTidakDikenal(t *testing.T) {
	status, body := panggil(t, appUji(t), "/produk?gudang=Gudang%20Sebelah")
	if status != 400 {
		t.Fatalf("ingin 400, dapat %d", status)
	}
	if _, ada := body["error"]; !ada {
		t.Fatalf("ingin field error, dapat %v", body)
	}
}

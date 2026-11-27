package warehouse

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wms-starter/internal/config"
	"wms-starter/internal/master"
)

// Uji gabungan: app lengkap dengan sumber pesanan tiruan lewat HTTP.
func TestAmbilPesananDanPickList(t *testing.T) {
	pesanan := map[string]string{
		"SO-1": `{"order_id":"SO-1","status":"APPROVED","items":[{"sku":"A-1","qty":2}]}`,
		"SO-2": `{"order_id":"SO-2","status":"APPROVED","items":[{"sku":"A-1","qty":5}]}`,
		"SO-3": `{"order_id":"SO-3","status":"NEW","items":[]}`,
		"SO-4": `{"order_id":"SO-4","status":"CANCELLED","items":[]}`,
		"SO-5": `{"order_id":"SO-5","status":"PICKING","items":[]}`,
	}
	sumber := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/orders" {
			io.WriteString(w, `{"data":{"orders":[`+pesanan["SO-1"]+`,`+pesanan["SO-2"]+`],"total":2}}`)
			return
		}
		p, ada := pesanan[strings.TrimPrefix(r.URL.Path, "/orders/")]
		if !ada {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		io.WriteString(w, `{"data":`+p+`}`)
	}))
	defer sumber.Close()

	repo, err := master.Baru([]master.Produk{{SKU: "A-1", Nama: "A", Gudang: master.GudangPacking, Rak: "PK-A01"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	app := NewApp(config.Config{SumberURL: sumber.URL, OriginFrontend: "http://localhost:3000"}, repo)

	// Berurutan: tiap langkah bergantung pada langkah sebelumnya.
	langkah := []struct {
		method, path string
		status       int
		memuat       string
	}{
		{"GET", "/pick-list", 200, `"jumlah_pesanan":2,"rak":[{"rak":"PK-A01","barang":[{"sku":"A-1","nama":"A","qty":7}]}]`},
		{"POST", "/pesanan/SO-1/ambil", 200, `"order_id":"SO-1","status":"PICKING"`},
		// Permintaan lain di antaranya memakai ulang buffer Fiber.
		{"POST", "/pesanan/XX-9/ambil", 404, "tidak ditemukan"},
		{"POST", "/pesanan/SO-1/ambil", 409, "sudah diambil"},
		{"POST", "/pesanan/SO-3/ambil", 409, "belum disetujui"},
		{"POST", "/pesanan/SO-4/ambil", 409, "dibatalkan"},
		{"POST", "/pesanan/SO-5/ambil", 409, "sudah diambil"},
		{"POST", "/pesanan/a.b/ambil", 404, "tidak ditemukan"},
		{"GET", "/pick-list", 200, `"jumlah_pesanan":1,"rak":[{"rak":"PK-A01","barang":[{"sku":"A-1","nama":"A","qty":5}]}]`},
		{"GET", "/pesanan", 200, `{"data":[{"order_id":"SO-2"`},
		{"POST", "/pesanan/SO-2/ambil", 200, `"status":"PICKING"`},
		{"GET", "/pesanan", 200, `{"data":[]}`},
		{"GET", "/pick-list", 200, `"jumlah_pesanan":0,"rak":[]`},
	}
	for _, l := range langkah {
		resp, err := app.Test(httptest.NewRequest(l.method, l.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != l.status || !strings.Contains(string(body), l.memuat) {
			t.Fatalf("%s %s: ingin %d memuat %s, dapat %d %s", l.method, l.path, l.status, l.memuat, resp.StatusCode, body)
		}
	}
}

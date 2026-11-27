package pesanan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

// sumberPalsu meniru paginasi sumber: page_size dipotong ke 100.
func sumberPalsu(t *testing.T, jumlah int) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/orders" || q.Get("status") != "APPROVED" {
			t.Errorf("permintaan tak terduga: %s", r.URL)
		}
		page, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("page_size"))
		if size > 100 {
			size = 100
		}
		orders := []Pesanan{}
		for i := (page - 1) * size; i < page*size && i < jumlah; i++ {
			orders = append(orders, Pesanan{OrderID: fmt.Sprintf("SO-%04d", i), Status: "APPROVED"})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"orders": orders, "total": jumlah}})
	}))
	t.Cleanup(s.Close)
	return s
}

func TestSemuaHalamanDiambil(t *testing.T) {
	for _, jumlah := range []int{0, 1, 100, 101, 250} {
		hasil, err := NewClient(sumberPalsu(t, jumlah).URL).SiapDiambil(context.Background())
		if err != nil {
			t.Fatalf("%d pesanan: %v", jumlah, err)
		}
		if len(hasil) != jumlah {
			t.Fatalf("ingin %d pesanan, dapat %d", jumlah, len(hasil))
		}
	}
}

func TestSumberBermasalahMenghasilkanGalat(t *testing.T) {
	const satu = `{"order_id":"SO-1","status":"APPROVED","items":[]}`
	kasus := map[string]struct {
		status int
		body   string
	}{
		"status 500":        {500, `{"error":"rusak"}`},
		"bukan JSON":        {200, `<html>`},
		"tanpa data":        {200, `{}`},
		"tanpa total":       {200, `{"data":{"orders":[]}}`},
		"kurang dari total": {200, `{"data":{"orders":[],"total":3}}`},
		"pesanan berulang":  {200, `{"data":{"orders":[` + satu + `],"total":2}}`},
		"status bukan siap": {200, `{"data":{"orders":[{"order_id":"SO-1","status":"NEW"}],"total":1}}`},
		"order_id kosong":   {200, `{"data":{"orders":[{"status":"APPROVED"}],"total":1}}`},
	}
	for nama, k := range kasus {
		t.Run(nama, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(k.status)
				io.WriteString(w, k.body)
			}))
			defer s.Close()
			hasil, err := NewClient(s.URL).SiapDiambil(context.Background())
			if err == nil {
				t.Fatalf("ingin galat, dapat %+v", hasil)
			}
		})
	}
}

func TestSumberMati(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	s.Close()
	if _, err := NewClient(s.URL).SiapDiambil(context.Background()); err == nil {
		t.Fatal("ingin galat")
	}
}

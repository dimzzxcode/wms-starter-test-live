// Package produk adalah contoh lengkap satu fitur (handler -> service -> repository).
// Ikuti pola ini untuk fitur baru.
package produk

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
)

func Daftarkan(r fiber.Router, svc *Service) {
	r.Get("/produk", daftar(svc))
}

// GET /produk?gudang=Packing
func daftar(svc *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		gudang := c.Query("gudang")
		hasil, err := svc.Daftar(gudang)
		if errors.Is(err, ErrGudangTidakDikenal) {
			return httpx.Gagal(c, fiber.StatusBadRequest,
				fmt.Sprintf("gudang %q tidak dikenal; pilihan: %s", gudang, strings.Join(master.DaftarGudang, ", ")))
		}
		if err != nil {
			return err
		}
		return httpx.OK(c, hasil)
	}
}

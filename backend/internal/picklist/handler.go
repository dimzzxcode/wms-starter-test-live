package picklist

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
)

func Daftarkan(r fiber.Router, svc *Service) {
	r.Get("/pick-list", susun(svc))
}

// GET /pick-list?gudang=Packing
func susun(svc *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		gudang := c.Query("gudang")
		hasil, err := svc.Susun(c.UserContext(), gudang)
		if errors.Is(err, ErrGudangTidakDikenal) {
			return httpx.Gagal(c, fiber.StatusBadRequest,
				fmt.Sprintf("gudang %q tidak dikenal; pilihan: %s", gudang, strings.Join(master.DaftarGudang, ", ")))
		}
		if errors.Is(err, ErrSumberGagal) {
			log.Printf("pick list: %v", err)
			return httpx.Gagal(c, fiber.StatusBadGateway,
				"pesanan tidak bisa diambil lengkap dari sumber pesanan; coba lagi")
		}
		if err != nil {
			return err
		}
		return httpx.OK(c, hasil)
	}
}

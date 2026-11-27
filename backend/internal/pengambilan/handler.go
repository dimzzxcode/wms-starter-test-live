package pengambilan

import (
	"errors"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"

	"wms-starter/internal/httpx"
	"wms-starter/internal/pesanan"
)

func Daftarkan(r fiber.Router, svc *Service) {
	r.Get("/pesanan", daftar(svc))
	r.Post("/pesanan/:id/ambil", ambil(svc))
}

// GET /pesanan: pesanan yang siap diambil dan belum diambil.
func daftar(svc *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		hasil, err := svc.SiapDiambil(c.UserContext())
		if errors.Is(err, ErrSumberGagal) {
			return sumberGagal(c, err)
		}
		if err != nil {
			return err
		}
		return httpx.OK(c, hasil)
	}
}

// POST /pesanan/:id/ambil
func ambil(svc *Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		p, err := svc.Ambil(c.UserContext(), id)
		var tidakSiap TidakSiapError
		switch {
		case errors.Is(err, pesanan.ErrTidakDitemukan):
			return httpx.Gagal(c, fiber.StatusNotFound, fmt.Sprintf("pesanan %q tidak ditemukan", id))
		case errors.Is(err, ErrSudahDiambil):
			return httpx.Gagal(c, fiber.StatusConflict, fmt.Sprintf("pesanan %s sudah diambil", id))
		case errors.As(err, &tidakSiap):
			return httpx.Gagal(c, fiber.StatusConflict,
				fmt.Sprintf("pesanan %s tidak bisa diambil: %s", id, alasan(tidakSiap.Status)))
		case errors.Is(err, ErrSumberGagal):
			return sumberGagal(c, err)
		case err != nil:
			return err
		}
		return httpx.OK(c, p)
	}
}

func alasan(status string) string {
	switch status {
	case "NEW":
		return "belum disetujui admin"
	case "CANCELLED":
		return "sudah dibatalkan"
	case pesanan.StatusDiambil:
		return "sudah diambil"
	default:
		return fmt.Sprintf("status %q bukan siap diambil", status)
	}
}

func sumberGagal(c *fiber.Ctx, err error) error {
	log.Printf("pesanan: %v", err)
	return httpx.Gagal(c, fiber.StatusBadGateway, "sumber pesanan tidak bisa dihubungi dengan benar; coba lagi")
}

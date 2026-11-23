// Package httpx menyeragamkan bentuk respons HTTP.
//
//	sukses: {"data": ...}
//	gagal:  {"error": "pesan yang bisa dibaca orang"}
package httpx

import (
	"errors"

	"github.com/gofiber/fiber/v2"
)

func OK(c *fiber.Ctx, data any) error {
	return c.JSON(fiber.Map{"data": data})
}

// Gagal menulis respons galat. Kembalikan hasilnya langsung dari handler:
//
//	return httpx.Gagal(c, fiber.StatusBadRequest, "pesan")
func Gagal(c *fiber.Ctx, status int, pesan string) error {
	return c.Status(status).JSON(fiber.Map{"error": pesan})
}

// ErrorHandler dipakai fiber.Config supaya galat yang lolos dari handler
// tetap berbentuk {"error": ...}.
func ErrorHandler(c *fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		status = fe.Code
	}
	return Gagal(c, status, err.Error())
}

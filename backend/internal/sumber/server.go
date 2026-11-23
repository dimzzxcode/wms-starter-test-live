// Package sumber MENSIMULASIKAN service lain. Di sistem asli ini integration-service,
// yang menyimpan pesanan dari marketplace (Shopee, TikTok, Lazada).
//
// Anggap kode ini milik tim lain:
//   - jangan diubah, dan jangan diimpor dari kode warehouse;
//   - warehouse mengambil pesanan HANYA lewat HTTP, sesuai docs/KONTRAK-SUMBER.md.
package sumber

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

const (
	ukuranBawaan   = 25
	ukuranMaksimum = 100
)

var statusSah = map[string]bool{"NEW": true, "APPROVED": true, "PICKING": true, "CANCELLED": true}

type Item struct {
	SKU         string `json:"sku"`
	ProductName string `json:"product_name"`
	Qty         int    `json:"qty"`
}

type Order struct {
	OrderID   string `json:"order_id"`
	Channel   string `json:"channel"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	Items     []Item `json:"items"`
}

func NewApp(dataDir string) (*fiber.App, error) {
	raw, err := os.ReadFile(filepath.Join(dataDir, "orders.json"))
	if err != nil {
		return nil, fmt.Errorf("baca orders.json: %w", err)
	}
	var orders []Order
	if err := json.Unmarshal(raw, &orders); err != nil {
		return nil, fmt.Errorf("urai orders.json: %w", err)
	}
	sort.Slice(orders, func(i, j int) bool { return orders[i].OrderID < orders[j].OrderID })

	app := fiber.New(fiber.Config{AppName: "sumber-pesanan", DisableStartupMessage: true})
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[sumber]    ${time} ${status} ${method} ${path} ${queryParams}\n",
	}))
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"data": fiber.Map{"status": "ok"}})
	})
	app.Get("/orders", func(c *fiber.Ctx) error { return daftar(c, orders) })
	app.Get("/orders/:order_id", func(c *fiber.Ctx) error {
		id := c.Params("order_id")
		for _, o := range orders {
			if o.OrderID == id {
				return c.JSON(fiber.Map{"data": o})
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "pesanan tidak ditemukan"})
	})
	return app, nil
}

func daftar(c *fiber.Ctx, orders []Order) error {
	page, err := angka(c.Query("page"), 1)
	if err != nil || page < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "page harus angka >= 1"})
	}
	size, err := angka(c.Query("page_size"), ukuranBawaan)
	if err != nil || size < 1 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "page_size harus angka >= 1"})
	}
	if size > ukuranMaksimum {
		size = ukuranMaksimum
	}
	status := c.Query("status")
	if status != "" && !statusSah[status] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "status tidak dikenal"})
	}

	tersaring := orders
	if status != "" {
		tersaring = []Order{}
		for _, o := range orders {
			if o.Status == status {
				tersaring = append(tersaring, o)
			}
		}
	}
	awal := (page - 1) * size
	halaman := []Order{}
	if awal < len(tersaring) {
		akhir := awal + size
		if akhir > len(tersaring) {
			akhir = len(tersaring)
		}
		halaman = tersaring[awal:akhir]
	}
	return c.JSON(fiber.Map{"data": fiber.Map{
		"orders":    halaman,
		"page":      page,
		"page_size": size,
		"total":     len(tersaring),
	}})
}

func angka(s string, bawaan int) (int, error) {
	if s == "" {
		return bawaan, nil
	}
	return strconv.Atoi(s)
}

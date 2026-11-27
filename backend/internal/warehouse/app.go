// Package warehouse merakit warehouse-service: middleware, health, dan semua rute.
package warehouse

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"wms-starter/internal/config"
	"wms-starter/internal/httpx"
	"wms-starter/internal/master"
	"wms-starter/internal/pengambilan"
	"wms-starter/internal/pesanan"
	"wms-starter/internal/picklist"
	"wms-starter/internal/produk"
)

func NewApp(cfg config.Config, repo *master.Repository) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "warehouse-service",
		ErrorHandler:          httpx.ErrorHandler,
		DisableStartupMessage: true,
	})
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[warehouse] ${time} ${status} ${method} ${path} ${queryParams}\n",
	}))
	app.Use(cors.New(cors.Config{AllowOrigins: cfg.OriginFrontend}))

	app.Get("/health", health(cfg))
	produk.Daftarkan(app, produk.NewService(repo))

	// Rute fitur baru didaftarkan di sini.
	ambil := pengambilan.NewService(pesanan.NewClient(cfg.SumberURL))
	pengambilan.Daftarkan(app, ambil)
	// Pick list membaca lewat ambil, supaya pesanan yang sudah diambil tidak ikut.
	picklist.Daftarkan(app, picklist.NewService(repo, ambil))

	return app
}

// GET /health: warehouse hidup, dan apakah sumber pesanan bisa dijangkau.
func health(cfg config.Config) fiber.Handler {
	klien := http.Client{Timeout: 2 * time.Second}
	return func(c *fiber.Ctx) error {
		sumber := "ok"
		resp, err := klien.Get(cfg.SumberURL + "/health")
		if err != nil {
			sumber = "tidak terjangkau"
		} else {
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				sumber = "tidak sehat"
			}
		}
		return httpx.OK(c, fiber.Map{"status": "ok", "sumber": sumber})
	}
}

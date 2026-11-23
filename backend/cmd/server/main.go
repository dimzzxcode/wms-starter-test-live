// Menjalankan dua proses HTTP dalam satu biner:
//   - :8001 simulasi sumber pesanan (anggap service milik tim lain, lihat internal/sumber)
//   - :8000 warehouse-service (tempat kamu bekerja)
package main

import (
	"log"

	"wms-starter/internal/config"
	"wms-starter/internal/master"
	"wms-starter/internal/sumber"
	"wms-starter/internal/warehouse"
)

func main() {
	cfg := config.Muat()

	repo, err := master.Muat(cfg.DataDir)
	if err != nil {
		log.Fatalf("muat master: %v", err)
	}

	sim, err := sumber.NewApp(cfg.DataDir)
	if err != nil {
		log.Fatalf("siapkan sumber pesanan: %v", err)
	}
	go func() {
		log.Printf("sumber pesanan (simulasi) di %s", cfg.AlamatSumber)
		if err := sim.Listen(cfg.AlamatSumber); err != nil {
			log.Fatalf("sumber pesanan berhenti: %v", err)
		}
	}()

	app := warehouse.NewApp(cfg, repo)
	log.Printf("warehouse-service di %s (memanggil sumber di %s)", cfg.AlamatWarehouse, cfg.SumberURL)
	log.Fatal(app.Listen(cfg.AlamatWarehouse))
}

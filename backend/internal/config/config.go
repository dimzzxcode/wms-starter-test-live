// Package config membaca konfigurasi dari environment, dengan nilai bawaan untuk lokal.
package config

import "os"

type Config struct {
	AlamatWarehouse string // alamat listen warehouse-service
	AlamatSumber    string // alamat listen simulasi sumber pesanan
	SumberURL       string // URL yang dipakai warehouse untuk memanggil sumber pesanan
	DataDir         string // folder berkas JSON
	OriginFrontend  string // origin frontend yang diizinkan CORS
}

func Muat() Config {
	return Config{
		AlamatWarehouse: env("WAREHOUSE_ADDR", ":8000"),
		AlamatSumber:    env("SUMBER_ADDR", ":8001"),
		SumberURL:       env("SUMBER_URL", "http://localhost:8001"),
		DataDir:         env("DATA_DIR", "data"),
		OriginFrontend:  env("FRONTEND_ORIGIN", "http://localhost:3000"),
	}
}

func env(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}

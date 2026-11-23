# Jalankan dari folder ini. Tanpa `make` (mis. Windows)? Lihat README bagian "Tanpa make".

.PHONY: install run backend frontend test

install:
	cd backend && go mod download
	cd frontend && npm install

run:
	$(MAKE) -j2 backend frontend

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm run dev

test:
	cd backend && go test ./...

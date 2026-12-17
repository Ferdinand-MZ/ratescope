# RateScope: SPK Pemilihan Deposito Bank Terbaik (Metode SAW)

**RateScope** adalah aplikasi web full-stack **Sistem Pendukung Keputusan (SPK)** pemilihan deposito bank terbaik menggunakan metode **Simple Additive Weighting (SAW)** dengan backend **Single-Binary Go 1.22+** (`net/http`, `pgx/v5`, `shopspring/decimal`) dan frontend **React 18 + Vite 5 + Chart.js** lokal yang disematkan langsung via `//go:embed`.

## Fitur & Arsitektur Utama
- **Backend Go (`net/http` Go 1.22+)** tanpa ORM atau framework berat.
- **Database PostgreSQL 16+** (skema 3NF 9 tabel pada `migrations/001_init.sql` & seed awal `migrations/002_seed.sql`).
- **Aritmetika Presisi Tetap (`shopspring/decimal`)**: presisi internal 6 digit desimal, penyimpanan `NUMERIC`, dan pembulatan *half-up* 3 digit desimal pada laporan akhir.
- **Keamanan**: Argon2id password hashing, sesi cookie 256-bit (`HttpOnly`, `SameSite=Lax`, idle timeout 30 menit), proteksi CSRF `X-CSRF-Token`, rate limiting login (5x gagal/menit/IP+email -> HTTP 429), RBAC (`admin`, `analis`, `investor`), dan audit trail *append-only*.
- **Ekspor Laporan Resmi**: PDF A4 (`go-pdf/fpdf`), Excel `.xlsx` 4 sheet (`excelize/v2`), dan CSV RFC 4180 UTF-8 BOM.

## Cara Menjalankan
1. Salin konfigurasi lingkungan:
   ```bash
   cp .env.example .env
   ```
2. Jalankan PostgreSQL 16 (opsional via Docker Compose):
   ```bash
   docker compose up -d
   ```
3. Jalankan pengujian unit:
   ```bash
   go test -v ./...
   ```
4. Build frontend & single binary Go:
   ```bash
   cd web && npm install && npm run build && cd ..
   go build -o spk-deposito ./cmd/server
   ./spk-deposito
   ```
5. Buka `http://localhost:8080`.

## Akun Bawaan (Seed)
- **Admin**: `admin@spk-deposito.id` / `Admin123!`
- **Analis**: `analis@spk-deposito.id` / `Analis123!`
- **Investor**: `investor@spk-deposito.id` / `Investor123!`
